//go:build darwin && mac_release

package macnet

import (
	"golang.org/x/sys/unix"
	"net"
	"os"
	"testing"
	"time"
)

// No named socket is opened; both ends belong to the test process.
func pair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	fds, e := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if e != nil {
		t.Fatal(e)
	}
	wrap := func(fd int) *net.UnixConn {
		f := os.NewFile(uintptr(fd), "fixture")
		c, e := net.FileConn(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { c.Close() })
		return c.(*net.UnixConn)
	}
	return wrap(fds[0]), wrap(fds[1])
}

func TestMacSignedSocket(t *testing.T) {
	a, _ := pair(t)
	if InstalledCore() {
		t.Fatal("test process eligible for installation")
	}
	hash, e := SelfHash()
	if e != nil || len(hash) != 40 {
		t.Fatal("test signature", e)
	}
	if _, e = CheckPeer(a, 0, hash); e == nil {
		t.Fatal("wrong owner")
	}
	if _, e = CheckPeer(a, uint32(os.Getuid()), ""); e == nil {
		t.Fatal("wrong hash")
	}
	if pid, e := CheckPeer(a, uint32(os.Getuid()), hash); e != nil || pid != os.Getpid() {
		t.Fatalf("peer %d: %v", pid, e)
	}
}

func TestMacDescriptorProtocol(t *testing.T) {
	a, b := pair(t)
	for _, r := range []Request{{Op: "run"}, {Op: "proxy", Port: 80}, {Op: "open"}, {Op: "close", Port: 8000}, {Op: "start", Tun: &TunConfig{}}} {
		if send(a, r) == nil {
			t.Fatal(r)
		}
	}
	r := Request{Op: "open", Tun: &TunConfig{MTU: 1500}}
	if send(a, r) != nil {
		t.Fatal("send")
	}
	if got, e := Receive(b, false); e != nil || got.Tun.MTU != 1500 {
		t.Fatal(got, e)
	}
	rd, wr, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	defer wr.Close()
	if Reply(b, nil, int(wr.Fd())) != nil {
		t.Fatal("rights")
	}
	fd, e := readReply(a, true)
	if e != nil {
		t.Fatal(e)
	}
	defer unix.Close(fd)
	if _, e = unix.Write(fd, []byte("a")); e != nil {
		t.Fatal(e)
	}
	var got [1]byte
	if _, e = rd.Read(got[:]); e != nil || got[0] != 'a' {
		t.Fatal("wrong descriptor")
	}
	if Reply(b, nil, int(wr.Fd())) != nil {
		t.Fatal("rights")
	}
	if _, e = readReply(a, false); e != ErrLost {
		t.Fatal("unexpected descriptor accepted")
	}
	for _, v := range replies {
		if Reply(b, v, -1) != nil {
			t.Fatal("reply")
		}
		if _, e = readReply(a, false); e != v {
			t.Fatal(v, e)
		}
	}
}

func TestMacTunnelDisconnect(t *testing.T) {
	for _, crash := range []bool{true, false} {
		a, b := pair(t)
		finished := make(chan bool, 1)
		go func() {
			r, e := Receive(b, false)
			if e != nil || r.Op != "start" || Reply(b, nil, -1) != nil {
				finished <- false
				return
			}
			if !crash {
				r, e = Receive(b, true)
				if e != nil || r.Op != "close" || Reply(b, nil, -1) != nil {
					finished <- false
					return
				}
			}
			b.Close()
			finished <- true
		}()
		lost := make(chan bool, 1)
		session := Tunnel{c: a}
		if e := session.Start(func() { lost <- true }); e != nil {
			t.Fatal(e)
		}
		if crash {
			select {
			case <-lost:
			case <-time.After(3 * time.Second):
				t.Fatal("FD cleanup missed")
			}
		}
		if e := session.Close(); (e != nil) != crash {
			t.Fatal(e)
		}
		if !<-finished {
			t.Fatal("unexpected command")
		}
	}
}

func TestMacProxyObservedDisconnect(t *testing.T) {
	a, b := pair(t)
	proxy.conn = a
	defer func() { proxy.conn = nil; proxy.pending = false }()
	if !ProxyAlive() {
		t.Fatal("healthy lease marked dead")
	}
	b.Close()
	if ProxyAlive() || !proxy.pending || proxy.conn != nil {
		t.Fatal("old lease survived service restart")
	}
	if e := ClearProxy(); e != ErrUnavailable || !proxy.pending {
		t.Fatal("lost write acknowledged without confirmation")
	}
}

func TestMacPendingBeforeMutation(t *testing.T) {
	a, b := pair(t)
	proxy.conn = a
	defer func() { proxy.conn = nil; proxy.pending = false }()
	go func() {
		if _, e := Receive(b, false); e == nil {
			_ = Reply(b, ErrPending, -1)
		}
		b.Close()
	}()
	if err := SetProxy(30000, nil); err != ErrPending {
		t.Fatal(err)
	}
	if err := ClearProxy(); err != nil || proxy.pending {
		t.Fatal("spurious cleanup", err)
	}
}
