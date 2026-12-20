//go:build darwin && mac_release

// The launch daemon has no user store, keychain, subscription reader or
// general RPC endpoint. Only the fixed network protocol is accepted.
package main

import (
	"errors"
	"net"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/hacrubin/hacbox/core-daemon/internal/macnet"
	"github.com/hacrubin/hacbox/core-daemon/internal/mactun"
	"github.com/hacrubin/hacbox/core-daemon/internal/sysproxy"
)

type device interface {
	FD() int
	Start() error
	Close() error
}
type proxyDriver interface {
	Enable(int, []string) error
	Disable() error
	Recover() error
	CleanupPending() bool
	CheckTunnel() error
}

type service struct {
	proxy   proxyDriver
	open    func(macnet.TunConfig) (device, error)
	lock    func() (func(), error)
	owner   sync.Mutex
	pending atomic.Bool
}

func (s *service) recover() {
	if !s.owner.TryLock() {
		return
	}
	defer s.owner.Unlock()
	unlock, err := s.lock()
	if err != nil {
		s.pending.Store(true)
		return
	}
	defer unlock()
	s.pending.Store(s.proxy.Recover() != nil)
}

func (s *service) handle(c *net.UnixConn) {
	defer c.Close()
	first, err := macnet.Receive(c, false)
	if err != nil {
		return
	}
	if first.Op == "ping" {
		health, supported := s.proxy.(interface{ Healthy() bool })
		if s.pending.Load() || (supported && !health.Healthy()) {
			err = macnet.ErrPending
		}
		macnet.Reply(c, err, -1)
		return
	}
	// Only acknowledge a finished session after releasing both locks. The
	// next request may be a TUN/proxy switch on another connection.
	if result, reply := s.runLease(c, first); reply {
		macnet.Reply(c, result, -1)
	}
}

func (s *service) runLease(c *net.UnixConn, first macnet.Request) (result error, reply bool) {
	if !s.owner.TryLock() {
		return macnet.ErrBusy, true
	}
	defer s.owner.Unlock()
	unlock, err := s.lock()
	if err != nil {
		return macnet.ErrBusy, true
	}
	defer unlock()
	if err := s.proxy.Recover(); err != nil {
		s.pending.Store(true)
		if first.Op == "clean" && errors.Is(err, sysproxy.ErrDetachedCleanup) {
			// A previous close may have lost its reply after detachment.
			return nil, true
		}
		return macnet.ErrPending, true
	}
	s.pending.Store(false)
	switch first.Op {
	case "clean":
		return nil, true
	case "proxy":
		return nil, s.proxySession(c, first)
	case "open":
		return s.tunSession(c, *first.Tun)
	default:
		return macnet.ErrLost, true
	}
}

// A live session owns both locks, so the background recovery tick cannot
// operate while the owner is waiting for a close reply. Retry here with
// fresh settings instead. A persistent conflict is never forced through.
func (s *service) closeProxy() bool {
	started := time.Now()
	for _, pause := range [...]time.Duration{0, 100 * time.Millisecond, 300 * time.Millisecond} {
		if pause > 0 {
			if time.Since(started) >= macnet.Timeout/3 {
				break
			}
			time.Sleep(pause)
		}
		if s.proxy.Disable() == nil {
			s.pending.Store(s.proxy.CleanupPending())
			return true
		}
		s.pending.Store(true)
	}
	return false
}

func (s *service) proxySession(c *net.UnixConn, r macnet.Request) bool {
	// Treat EOF, malformed frames and failed sends as owner loss. A failed
	// normal stop keeps the live connection available for an explicit retry.
	for {
		var result error
		switch r.Op {
		case "proxy":
			if s.pending.Load() {
				result = macnet.ErrPending
			} else if err := s.proxy.Enable(r.Port, r.Bypass); errors.Is(err, sysproxy.ErrProxyChanged) {
				result = macnet.ErrConflict
			} else if err != nil {
				result = macnet.ErrProxy
			} else {
				s.pending.Store(false)
			}
		case "close":
			if s.closeProxy() {
				return true
			}
			result = macnet.ErrPending
		default:
			s.pending.Store(s.proxy.Disable() != nil || s.proxy.CleanupPending())
			return false
		}
		if macnet.Reply(c, result, -1) != nil {
			break
		}
		next, err := macnet.Receive(c, true)
		if err != nil {
			break
		}
		r = next
	}
	s.pending.Store(s.proxy.Disable() != nil || s.proxy.CleanupPending())
	return false
}

func (s *service) checkTunnel() error {
	switch err := s.proxy.CheckTunnel(); {
	case err == nil:
		return nil
	case errors.Is(err, sysproxy.ErrProxyChanged):
		return macnet.ErrConflict
	case errors.Is(err, sysproxy.ErrProxyRecoveryDeferred):
		return macnet.ErrPending
	default:
		return macnet.ErrTun
	}
}

func (s *service) tunSession(c *net.UnixConn, config macnet.TunConfig) (result error, reply bool) {
	if err := s.checkTunnel(); err != nil {
		return err, true
	}
	dev, err := s.open(config)
	if err != nil {
		return macnet.ErrTun, true
	}
	closeDevice := sync.OnceValue(dev.Close)
	defer closeDevice()
	if macnet.Reply(c, nil, dev.FD()) != nil {
		return nil, false
	}
	r, err := macnet.Receive(c, false)
	if err != nil {
		return nil, false
	}
	if r.Op == "start" {
		if err := s.checkTunnel(); err != nil {
			return err, true
		}
		if dev.Start() != nil {
			return macnet.ErrTun, true
		}
		if macnet.Reply(c, nil, -1) != nil {
			return nil, false
		}
		r, err = macnet.Receive(c, true)
	}
	if err == nil && r.Op == "close" {
		if closeDevice() != nil {
			return macnet.ErrTun, true
		}
		return nil, true
	}
	return nil, false
}

func serve(uid uint32, hash string) error {
	exe, err := os.Executable()
	if err != nil || exe != macnet.Tool {
		return macnet.ErrUnavailable
	}
	owner, err := sysproxy.NewServiceProxy(stateDir)
	if err != nil {
		return err
	}
	s := &service{proxy: owner, open: func(cfg macnet.TunConfig) (device, error) { return mactun.Open(cfg) }, lock: func() (func(), error) {
		f, err := lockService()
		if err != nil {
			return nil, err
		}
		return func() { f.Close() }, nil
	}}
	// A bootstrap may overlap the final milliseconds of the install lock.
	s.recover()
	if info, e := os.Lstat(macnet.Socket); e == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return macnet.ErrUnavailable
		}
		if err = os.Remove(macnet.Socket); err != nil {
			return err
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: macnet.Socket, Net: "unix"})
	if err != nil {
		return err
	}
	defer l.Close()
	if err = os.Chown(macnet.Socket, int(uid), -1); err != nil {
		return err
	}
	if err = os.Chmod(macnet.Socket, 0600); err != nil {
		return err
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(stop)
	go func() {
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				l.Close()
				return
			case <-tick.C:
				if s.pending.Load() {
					s.recover()
				}
			}
		}
	}()
	slots := make(chan struct{}, 8)
	for {
		c, err := l.AcceptUnix()
		if err != nil {
			return err
		}
		select {
		case slots <- struct{}{}:
			go func() {
				defer func() { <-slots }()
				if _, err := macnet.CheckPeer(c, uid, hash); err != nil {
					c.Close()
					return
				}
				s.handle(c)
			}()
		default:
			c.Close()
		}
	}
}

func run(args []string) error {
	if os.Getuid() != 0 || os.Geteuid() != 0 || len(args) != 3 || (args[0] != "serve" && args[0] != "install" && args[0] != "revoke") {
		return macnet.ErrUnavailable
	}
	uid, err := principal(args[1], args[2])
	if err != nil {
		return err
	}
	syscall.Umask(0077)
	if args[0] == "revoke" {
		return revoke(uid, args[2])
	}
	if err = secureDir(stateDir, true); err != nil {
		return err
	}
	switch args[0] {
	case "install":
		return install(uid, args[2])
	case "serve":
		return serve(uid, args[2])
	default:
		return macnet.ErrUnavailable
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, macnet.ErrBusy) {
			os.Exit(75)
		}
		if errors.Is(err, macnet.ErrPending) {
			os.Exit(76)
		}
		os.Exit(1)
	}
}
