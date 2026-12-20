package rpc

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/hacrubin/hacbox/core-daemon/internal/model"
)

// Schedule in wire order and deliberately run workers out of order.
func TestMacStopWinsDelayedStart(t *testing.T) {
	s, d := continuityServer(t)
	runContinuity(t, s, "DIRECT")
	before := d.starts
	late := s.streamDispatch(Request{Method: "core/start"})
	stop := s.streamDispatch(Request{Method: "core/stop"})
	whileStopping := s.streamDispatch(Request{Method: "core/start"})
	if _, err := stop(); err != nil {
		t.Fatal(err)
	}
	for _, queued := range []func() (any, error){late, whileStopping} {
		if _, err := queued(); !errors.Is(err, errMacStartCancelled) {
			t.Fatalf("delayed start returned %v", err)
		}
	}
	if s.engine.IsRunning() || d.active || d.starts != before || s.macStops.Load() != 0 {
		t.Fatal("late worker reopened stopped session")
	}
	if _, err := s.streamDispatch(Request{Method: "core/start"})(); err != nil || !s.engine.IsRunning() {
		t.Fatalf("fresh start was blocked: %v", err)
	}
}

func TestMacStopPreemptsWakeEvenWhenRestoreDeferred(t *testing.T) {
	if !model.IsMacRelease() {
		return
	}
	s, d := continuityServer(t)
	runContinuity(t, s, "DIRECT")
	check := persistentTunnel(t, s)
	d.deny = true
	s.wantRunningAfterRecovery = true
	s.pendingResume.active = true
	s.pendingHeal.active = true
	if err := s.stopCore(); err == nil {
		t.Fatal("still owned, expected deferred restore")
	}
	if s.isRecoveryTargetLocked() || s.pendingResume.active || s.pendingHeal.active || !s.macStopDeferred || s.wantRunningAfterRecovery {
		t.Fatal("manual stop left recovery enabled")
	}
	if err := s.startCore(); !errors.Is(err, errMacProxyPending) {
		t.Fatalf("pending owner restarted: %v", err)
	}
	check()
	d.deny = false
	if err := s.stopCore(); err != nil || s.macStopDeferred || d.active || s.engine.IsRunning() {
		t.Fatalf("retry did not finish: %v", err)
	}
}

// Exercise a real engine with ephemeral loopback listeners, never real proxy settings.
func TestMacStopRepeatedReleasesListener(t *testing.T) {
	s, d := continuityServer(t)
	for n := 0; n < 100; n++ {
		runContinuity(t, s, "DIRECT")
		addr := localAddress(s.store.Settings().MixedPort)
		if !checkLocalHandshake(s.store.Settings().MixedPort) {
			t.Fatalf("cycle %d inbound unavailable", n)
		}
		if err := s.stopCore(); err != nil || s.engine.IsRunning() || d.active || s.state != model.StateStopped {
			t.Fatalf("cycle %d stop: %v", n, err)
		}
		if c, err := net.DialTimeout("tcp4", addr, 300*time.Millisecond); err == nil {
			c.Close()
			t.Fatalf("cycle %d listener survived", n)
		}
	}
}
