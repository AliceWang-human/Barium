//go:build darwin && mac_release

package elevate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/hacrubin/hacbox/core-daemon/internal/macnet"
	"github.com/hacrubin/hacbox/core-daemon/internal/model"
)

// Set by the release packager AFTER the auxiliary binary has been signed.
var helperSHA256 string

const helperSource = "/Applications/Barium.app/Contents/Resources/bin/boreal-network"

// These pins belong to the original signed phase 11 core. The setup tool
// must never grant its own code identity access to the privileged service.
const (
	phase11Setup    = helperSource + "-setup"
	phase11CoreSize = 66989504
	phase11CoreSHA  = "afdd13f3e8a1dfa805d8a98f8df4a158f33e8b2490437ee61b04612db0c42a41"
	phase11CDHash   = "483d66f36efec989771093b914afbf18f9d1d3a3"
)

var (
	installFailure  = errors.New("mac_network_install_failed")
	revokeFailure   = errors.New("mac_network_revoke_failed")
	installLocation = errors.New("mac_network_install_location")
	installMu       sync.Mutex
	lowerHex        = regexp.MustCompile("^[0-9a-f]+$")
)

func serviceStatus(st model.PrivilegeStatus) model.PrivilegeStatus {
	st.TunReady = false
	if !macnet.InstalledCore() {
		st.Message = errMacAuthorization.Error()
		return st
	}
	st.ServiceInstalled = false
	if f, e := os.Lstat(macnet.Tool); e == nil && f.Mode().IsRegular() {
		st.ServiceInstalled = true
	}
	st.Message = macnet.ErrUnavailable.Error()
	err := macnet.Probe()
	if err == nil || errors.Is(err, macnet.ErrPending) {
		st.ServiceRunning = true
		st.ServiceInstalled = true
		st.TunReady = err == nil
		st.Message = ""
		if err != nil {
			st.Message = err.Error()
		}
	}
	return st
}

// No caller-controlled files or shell arguments. Stage via a byte copy in
// a private root directory, then verify that exact copy before execution.
// Replacing a file under /Applications during the prompt cannot swap the
// privileged executable. The daemon independently pins this client's CDHash.
func installCommand(uid int, cdhash, digest string) (string, error) {
	return serviceCommand("install", uid, cdhash, digest)
}

func serviceCommand(action string, uid int, cdhash, digest string) (string, error) {
	if action != "install" && action != "revoke" {
		return "", installFailure
	}
	if uid < 1 || uid > 2147483647 || len(cdhash) != 40 || len(digest) != 64 || !lowerHex.MatchString(cdhash) || !lowerHex.MatchString(digest) {
		return "", installFailure
	}
	return fmt.Sprintf(`set -eu
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin
d=$(/usr/bin/mktemp -d /private/var/run/boreal-install.XXXXXXXX)
trap 'cd /; /bin/rm -f "$d/helper"; /bin/rmdir "$d"' EXIT
/bin/cat '%s' > "$d/helper"
cd "$d"
echo '%s  helper' | /usr/bin/shasum -a 256 -c - >/dev/null
/bin/chmod 0700 "$d/helper"
/usr/bin/codesign --verify --strict "$d/helper"
"$d/helper" %s %d %s`, helperSource, digest, action, uid, cdhash), nil
}

const authorizeScript = `on run argv
 do shell script (item 1 of argv) with administrator privileges with prompt "Barium 需要安装系统权限服务，以便使用系统代理和 TUN。"
end run`

const revokeScript = `on run argv
 do shell script (item 1 of argv) with administrator privileges with prompt "撤销 Barium 的系统权限并卸载辅助服务。系统代理和 TUN 将无法使用，直到重新授权。"
end run`

func RequestInstallService(executable, _, _ string) error {
	if executable == "" {
		return serviceUnavailable()
	}
	if !macnet.InstalledCore() {
		return installLocation
	}
	if !installMu.TryLock() {
		return macnet.ErrBusy
	}
	defer installMu.Unlock()
	if err := macnet.Probe(); err == nil || errors.Is(err, macnet.ErrPending) {
		return err
	}
	hash, err := macnet.SelfHash()
	if err != nil {
		return installFailure
	}
	command, err := installCommand(os.Getuid(), hash, helperSHA256)
	if err != nil {
		return err
	}
	if err := verifyInstallBinary(helperSource, helperSHA256, 0); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := authorizeInstall(ctx, command); err != nil {
		return err
	}
	for i := 0; i < 50 && ctx.Err() == nil; i++ {
		if err = macnet.Probe(); err == nil {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	if errors.Is(err, macnet.ErrPending) {
		return err
	}
	return installFailure
}

// Revoke only the current core's authenticated grant. Never interpret an
// absent or unauthenticated response as permission to remove a different job.
func RequestUninstallService(executable string) error {
	if executable == "" {
		return serviceUnavailable()
	}
	if executable != macnet.Core || !macnet.InstalledCore() {
		return installLocation
	}
	return requestRevoke(os.Getuid(), helperSHA256, macnet.Probe, macnet.SelfHash, verifyInstallBinary, authorizeRevoke)
}

func requestRevoke(uid int, digest string, probe func() error, identity func() (string, error),
	verify func(string, string, int64) error, authorize func(context.Context, string) error) error {
	if !installMu.TryLock() {
		return macnet.ErrBusy
	}
	defer installMu.Unlock()
	if err := probe(); err != nil {
		return err
	}
	hash, err := identity()
	if err != nil {
		return revokeFailure
	}
	command, err := serviceCommand("revoke", uid, hash, digest)
	if err != nil || verify(helperSource, digest, 0) != nil {
		return revokeFailure
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return authorize(ctx, command)
}

// RequestPhase11HelperInstall is the one-shot update path for the existing
// core. Only that core can probe the job, including after a successful install.
func RequestPhase11HelperInstall() error {
	exe, err := os.Executable()
	if err != nil {
		return installLocation
	}
	return installPhase11(exe, os.Getuid(), os.Geteuid(), helperSHA256, verifyInstallBinary, authorizeInstall)
}

func installPhase11(exe string, uid, euid int, digest string, verify func(string, string, int64) error, authorize func(context.Context, string) error) error {
	if exe != phase11Setup || uid <= 0 || uid != euid {
		return installLocation
	}
	if !installMu.TryLock() {
		return macnet.ErrBusy
	}
	defer installMu.Unlock()
	command, err := installCommand(uid, phase11CDHash, digest)
	if err != nil {
		return err
	}
	if err := verify(macnet.Core, phase11CoreSHA, phase11CoreSize); err != nil {
		return err
	}
	if err := verify(helperSource, digest, 0); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return authorize(ctx, command)
}

func verifyInstallBinary(path, digest string, exactSize int64) error {
	const limit = 64 << 20
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > limit || (exactSize != 0 && info.Size() != exactSize) {
		return installFailure
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return installFailure
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return installFailure
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, limit+1))
	if err != nil || n != info.Size() || hex.EncodeToString(h.Sum(nil)) != digest {
		return installFailure
	}
	return nil
}

func authorizeInstall(ctx context.Context, command string) error {
	return authorizeService(ctx, authorizeScript, command, installFailure)
}

func authorizeRevoke(ctx context.Context, command string) error {
	return authorizeService(ctx, revokeScript, command, revokeFailure)
}

func authorizeService(ctx context.Context, script, command string, failure error) error {
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, command)
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=en_US.UTF-8"}
	if output, err := cmd.CombinedOutput(); err != nil {
		if strings.Contains(string(output), "(75)") {
			return macnet.ErrBusy
		}
		if strings.Contains(string(output), "(76)") {
			return macnet.ErrPending
		}
		return failure
	}
	return nil
}
