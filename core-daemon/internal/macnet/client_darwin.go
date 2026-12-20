//go:build darwin && mac_release

package macnet

import (
	"errors"
	"net"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// The path restriction is also applied to probes. A development or Lab
// process must not contact the installed service, even for a status check.
func InstalledCore() bool {
	exe, err := os.Executable()
	return err == nil && exe == Core && os.Getuid() != 0 && os.Getuid() == os.Geteuid()
}

func peerUID(c *net.UnixConn) (uint32, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return 0, err
	}
	var cred *unix.Xucred
	var inner error
	err = raw.Control(func(fd uintptr) { cred, inner = unix.GetsockoptXucred(int(fd), 0, unix.LOCAL_PEERCRED) })
	if err != nil || inner != nil || cred == nil {
		return 0, ErrUnavailable
	}
	return cred.Uid, nil
}

func exchange(c *net.UnixConn, r Request) (int, error) {
	if err := send(c, r); err != nil {
		return -1, err
	}
	return readReply(c, r.Op == "open")
}

// Idle status reads do not start a process. With a live proxy, use the
// existing lease to detect a handoff without opening a second connection.
func Probe(expected string) error {
	g, err := coreGrant()
	if err != nil || g.SHA256 != expected {
		return ErrUnavailable
	}
	if !proxy.TryLock() {
		return nil
	}
	defer proxy.Unlock()
	if proxy.pending {
		return ErrPending
	}
	if proxy.conn == nil {
		return nil
	}
	_, err = exchange(proxy.conn, Request{Op: "ping"})
	if err != nil && !errors.Is(err, ErrPending) {
		proxy.conn.Close()
		proxy.conn = nil
		proxy.pending = true
		return ErrPending
	}
	return err
}

var proxy struct {
	sync.Mutex
	conn    *net.UnixConn
	pending bool
}

func SetProxy(port int, bypass []string) error {
	proxy.Lock()
	defer proxy.Unlock()
	if proxy.conn == nil {
		c, err := dial()
		if err != nil {
			return err
		}
		proxy.conn = c
	}
	_, err := exchange(proxy.conn, Request{Op: "proxy", Port: port, Bypass: bypass})
	proxy.pending = errors.Is(err, ErrLost)
	if proxy.pending || errors.Is(err, ErrBusy) || errors.Is(err, ErrPending) {
		proxy.conn.Close()
		proxy.conn = nil
	}
	return err
}

// Check this lease, not a fresh connection to a potentially restarted daemon.
// No bytes are consumed, and status reads never request a preferences write.
func ProxyAlive() bool {
	proxy.Lock()
	defer proxy.Unlock()
	if proxy.conn == nil {
		return false
	}
	raw, err := proxy.conn.SyscallConn()
	var alive bool
	if err == nil {
		err = raw.Control(func(fd uintptr) {
			var b [1]byte
			n, _, e := unix.Recvfrom(int(fd), b[:], unix.MSG_PEEK|unix.MSG_DONTWAIT)
			alive = n > 0 || errors.Is(e, unix.EAGAIN) || errors.Is(e, unix.EINTR)
		})
	}
	if err == nil && alive {
		return true
	}
	proxy.conn.Close()
	proxy.conn = nil
	proxy.pending = true
	return false
}

func ClearProxy() error {
	proxy.Lock()
	defer proxy.Unlock()
	if proxy.conn == nil {
		if !proxy.pending {
			return nil
		}
		c, err := dial()
		if err != nil {
			return err
		}
		defer c.Close()
		_, err = exchange(c, Request{Op: "clean"})
		if err == nil {
			proxy.pending = false
		}
		return err
	}
	_, err := exchange(proxy.conn, Request{Op: "close"})
	proxy.pending = errors.Is(err, ErrLost)
	if err == nil || proxy.pending {
		proxy.conn.Close()
		proxy.conn = nil
	}
	return err
}

// Tunnel holds the control socket. The descriptor is owned independently by
// the caller. Both copies must be released, even if either process crashes.
type Tunnel struct {
	c    *net.UnixConn
	done chan error
	once sync.Once
	err  error
}

func OpenTunnel(cfg TunConfig) (*Tunnel, int, error) {
	c, err := dial()
	if err != nil {
		return nil, -1, err
	}
	fd, err := exchange(c, Request{Op: "open", Tun: &cfg})
	if err != nil {
		c.Close()
		return nil, -1, err
	}
	return &Tunnel{c: c}, fd, nil
}

func (t *Tunnel) Start(lost func()) error {
	if _, err := exchange(t.c, Request{Op: "start"}); err != nil {
		return err
	}
	if err := t.c.SetReadDeadline(time.Time{}); err != nil {
		return err
	}
	t.done = make(chan error, 1)
	go func() {
		var b [1]byte
		n, err := t.c.Read(b[:])
		if n != 1 || err != nil || b[0] != 0 {
			t.done <- ErrLost
			lost()
			return
		}
		t.done <- nil
	}()
	return nil
}

func (t *Tunnel) Close() error {
	t.once.Do(func() {
		defer t.c.Close()
		if t.done == nil {
			_, t.err = exchange(t.c, Request{Op: "close"})
			return
		}
		if t.err = send(t.c, Request{Op: "close"}); t.err == nil {
			t.c.SetReadDeadline(time.Now().Add(Timeout))
			t.err = <-t.done
		}
	})
	return t.err
}
