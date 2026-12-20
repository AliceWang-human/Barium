//go:build darwin && mac_release

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/hacrubin/hacbox/core-daemon/internal/macnet"
	"golang.org/x/sys/unix"
)

const (
	plist    = "/Library/LaunchDaemons/" + macnet.Label + ".plist"
	stateDir = "/private/var/db/" + macnet.Label
)

func principal(uid, hash string) (uint32, error) {
	n, e := strconv.ParseUint(uid, 10, 32)
	b, err := hex.DecodeString(hash)
	if e != nil || err != nil || len(b) != 20 || n == 0 || n > 2147483647 || strconv.FormatUint(n, 10) != uid {
		return 0, macnet.ErrUnavailable
	}
	return uint32(n), nil
}

// A root-private lock serializes replacement with every live network lease.
// A newer client cannot boot out a service in use by an older build.
func lockService() (*os.File, error) {
	f, err := os.OpenFile(stateDir+"/network.lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, macnet.ErrBusy
	}
	return f, nil
}

func secureDir(path string, private bool) error {
	mode := os.FileMode(0755)
	if private {
		mode = 0700
	}
	if err := os.Mkdir(path, mode); err != nil && !os.IsExist(err) {
		return err
	}
	return checkSecureDir(path, private)
}

func checkSecureDir(path string, private bool) error {
	st, err := os.Lstat(path)
	if err != nil || !st.IsDir() || st.Sys().(*syscall.Stat_t).Uid != 0 || st.Mode().Perm()&0022 != 0 || private && st.Mode().Perm() != 0700 {
		return macnet.ErrUnavailable
	}
	return nil
}

func job(uid uint32, hash string) []byte {
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array>
<string>%s</string><string>serve</string><string>%d</string><string>%s</string>
</array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>ProcessType</key><string>Background</string>
<key>ThrottleInterval</key><integer>3</integer>
</dict></plist>
`, macnet.Label, macnet.Tool, uid, hash))
}

func launchctl(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/launchctl", args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=/var/root"}
	return cmd.Run()
}

func replace(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".boreal-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func previous(path string) ([]byte, error) {
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || st.Sys().(*syscall.Stat_t).Uid != 0 || st.Size() > 64<<20 {
		return nil, macnet.ErrUnavailable
	}
	return os.ReadFile(path)
}

func install(owner uint32, hash string) error {
	for _, p := range []string{filepath.Dir(macnet.Tool), filepath.Dir(plist)} {
		if err := secureDir(p, false); err != nil {
			return err
		}
	}
	lease, err := lockService()
	if err != nil {
		return err
	}
	defer lease.Close()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	binary, err := previous(exe)
	if err != nil || len(binary) == 0 {
		return macnet.ErrUnavailable
	}
	old, err := previous(macnet.Tool)
	if err != nil {
		return err
	}
	prior, err := previous(plist)
	if err != nil {
		return err
	}
	target := "system/" + macnet.Label
	running := launchctl("print", target) == nil
	next := job(owner, hash)
	if running && bytes.Equal(binary, old) && bytes.Equal(prior, next) {
		return nil
	}
	if running {
		if old == nil || prior == nil {
			return macnet.ErrBusy
		}
		if err = launchctl("bootout", target); err != nil {
			return err
		}
	}
	if err = replace(macnet.Tool, binary, 0755); err == nil {
		err = replace(plist, next, 0644)
	}
	if err == nil {
		err = launchctl("bootstrap", "system", plist)
	}
	if err == nil {
		return nil
	}
	// Restore both files together before attempting to restart an older job.
	undo := func(path string, data []byte, mode os.FileMode) error {
		if data == nil {
			return os.Remove(path)
		}
		return replace(path, data, mode)
	}
	rollback := errors.Join(undo(macnet.Tool, old, 0755), undo(plist, prior, 0644))
	if running && rollback == nil {
		rollback = launchctl("bootstrap", "system", plist)
	}
	return errors.Join(err, rollback)
}
