//go:build darwin && mac_release

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/hacrubin/hacbox/core-daemon/internal/macnet"
	"github.com/hacrubin/hacbox/core-daemon/internal/sysproxy"
)

// Revoke runs only from the verified, root-staged copy. No user path,
// launchd job name or network operation is accepted as an argument.
func revoke(owner uint32, hash string) error {
	if err := checkSecureDir(stateDir, true); err != nil {
		return err
	}
	for _, dir := range []string{filepath.Dir(macnet.Tool), filepath.Dir(plist)} {
		if err := checkSecureDir(dir, false); err != nil {
			return err
		}
	}
	exe, err := os.Executable()
	if err != nil || exe == macnet.Tool {
		return macnet.ErrUnavailable
	}
	return revokeJob(owner, hash, exe, revokeOps{
		lock: lockService, pending: sysproxy.PendingRecovery, read: previous,
		ctl: launchctl, wait: waitForShutdown, remove: os.Remove, restore: replace,
	})
}

// Launchd may acknowledge the request before the process closes its
// listener. Keep the lease blocked until serve's SIGTERM handler unlinks it.
func waitForShutdown() error {
	for range 100 {
		if _, err := os.Lstat(macnet.Socket); os.IsNotExist(err) {
			return nil
		} else if err != nil {
			return err
		}
		time.Sleep(25 * time.Millisecond)
	}
	return macnet.ErrUnavailable
}

type revokeOps struct {
	lock    func() (*os.File, error)
	pending func(string) (bool, error)
	read    func(string) ([]byte, error)
	ctl     func(...string) error
	wait    func() error
	remove  func(string) error
	restore func(string, []byte, os.FileMode) error
}

func revokeJob(owner uint32, hash, exe string, ops revokeOps) error {
	// The administrator prompt may have taken minutes. Revalidate under
	// the same lock held by every lease, recovery and helper replacement.
	lease, err := ops.lock()
	if err != nil {
		return err
	}
	defer lease.Close()
	if pending, err := ops.pending(stateDir); err != nil || pending {
		return macnet.ErrPending
	}
	prior, err := ops.read(plist)
	if err != nil || !bytes.Equal(prior, job(owner, hash)) {
		return macnet.ErrUnavailable
	}
	binary, err := ops.read(exe)
	if err != nil || len(binary) == 0 {
		return macnet.ErrUnavailable
	}
	old, err := ops.read(macnet.Tool)
	if err != nil || !bytes.Equal(old, binary) {
		return macnet.ErrUnavailable
	}

	// Only a successful bootout of our specific job permits file removal.
	// Keep private locks and any recovery metadata intact across reinstalls.
	if err := ops.ctl("bootout", "system/"+macnet.Label); err != nil {
		return err
	}
	if err := ops.wait(); err != nil {
		return err
	}
	if err := ops.remove(plist); err != nil {
		return errors.Join(err, ops.ctl("bootstrap", "system", plist))
	}
	if err := ops.remove(macnet.Tool); err != nil {
		if undo := ops.restore(plist, prior, 0644); undo != nil {
			return errors.Join(err, undo)
		}
		return errors.Join(err, ops.ctl("bootstrap", "system", plist))
	}
	return nil
}
