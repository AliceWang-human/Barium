//go:build darwin && mac_release

package elevate

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hacrubin/hacbox/core-daemon/internal/macnet"
)

// All paths and authorization calls are observed by fakes. This process must
// never contact the installed job, including after a successful installation.
func TestMacPhase11Install(t *testing.T) {
	const (
		setup      = "/Applications/Barium.app/Contents/Resources/bin/boreal-network-setup"
		core       = "/Applications/Barium.app/Contents/Resources/bin/boreal-core"
		helper     = "/Applications/Barium.app/Contents/Resources/bin/boreal-network"
		coreSHA    = "afdd13f3e8a1dfa805d8a98f8df4a158f33e8b2490437ee61b04612db0c42a41"
		coreCDHash = "483d66f36efec989771093b914afbf18f9d1d3a3"
	)
	digest := strings.Repeat("b", 64)
	for _, tc := range []struct {
		name, failPath       string
		result               error
		wantFiles, wantCalls int
	}{
		{"original core", "", nil, 2, 1},
		{"changed core", core, installFailure, 1, 0},
		{"changed helper", helper, installFailure, 2, 0},
		{"busy", "", macnet.ErrBusy, 2, 1},
		{"cancelled", "", installFailure, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files, calls := 0, 0
			verify := func(path, sha string, size int64) error {
				files++
				if !(files == 1 && path == core && sha == coreSHA && size == 66989504 ||
					files == 2 && path == helper && sha == digest && size == 0) {
					t.Fatalf("unexpected verification %d: %q %s %d", files, path, sha, size)
				}
				if path == tc.failPath {
					return installFailure
				}
				return nil
			}
			authorize := func(ctx context.Context, command string) error {
				calls++
				want, err := installCommand(501, coreCDHash, digest)
				_, bounded := ctx.Deadline()
				if files != 2 || !bounded || err != nil || command != want || !strings.HasSuffix(command, "install 501 "+coreCDHash) {
					t.Fatal("unexpected authorization request")
				}
				return tc.result
			}
			err := installPhase11(setup, 501, 501, digest, verify, authorize)
			if err != tc.result || calls != tc.wantCalls || files != tc.wantFiles {
				t.Fatalf("result %v, verified %d files, requested authorization %d times", err, files, calls)
			}
		})
	}
}

func TestMacPhase11RefuseBeforeInstall(t *testing.T) {
	verify := func(string, string, int64) error { t.Fatal("unexpected file access"); return nil }
	auth := func(context.Context, string) error { t.Fatal("unexpected authorization"); return nil }
	digest := strings.Repeat("a", 64)
	for _, tc := range []struct {
		path      string
		uid, euid int
		digest    string
	}{
		{"", 501, 501, digest}, {macnet.Core, 501, 501, digest}, {"/tmp/boreal-network-setup", 501, 501, digest},
		{phase11Setup, 0, 0, digest}, {phase11Setup, 501, 0, digest}, {phase11Setup, 501, 502, digest},
		{phase11Setup, 501, 501, ""}, {phase11Setup, 501, 501, digest[:63] + ";"},
	} {
		if err := installPhase11(tc.path, tc.uid, tc.euid, tc.digest, verify, auth); err == nil {
			t.Fatal("unsafe setup process accepted")
		}
	}
	installMu.Lock()
	defer installMu.Unlock()
	if err := installPhase11(phase11Setup, 501, 501, digest, verify, auth); err != macnet.ErrBusy {
		t.Fatalf("competing install returned %v", err)
	}
}

func TestMacPhase11VerifyInstallBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture")
	data := []byte("offline fixture")
	if err := os.WriteFile(path, data, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal(err)
	}
	sha := fmt.Sprintf("%x", sha256.Sum256(data))
	n := int64(len(data))
	for _, tc := range []struct {
		path, digest string
		size         int64
		ok           bool
	}{
		{path, sha, n, true}, {path, sha, 0, true}, {path, sha, n + 1, false}, {path, strings.Repeat("0", 64), n, false},
		{path + ".link", sha, n, false}, {dir, sha, 0, false}, {path + ".missing", sha, n, false},
	} {
		if err := verifyInstallBinary(tc.path, tc.digest, tc.size); (err == nil) != tc.ok {
			t.Fatalf("%+v gave %v", tc, err)
		}
	}
}

func TestMacServiceInstallBoundary(t *testing.T) {
	digest := strings.Repeat("a", 64)
	hash := strings.Repeat("3", 40)
	for _, tc := range []struct {
		uid          int
		hash, digest string
	}{
		{0, hash, digest}, {-1, hash, digest}, {501, "", digest}, {501, hash, ""}, {501, "$" + hash[1:], digest}, {501, hash, digest[:63] + "\n"},
	} {
		if _, e := installCommand(tc.uid, tc.hash, tc.digest); e == nil {
			t.Fatal("accepted invalid installer input")
		}
	}
	cmd, err := installCommand(501, hash, digest)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cmd, helperSource) || !strings.Contains(cmd, "/usr/bin/shasum -a 256 -c -") || !strings.Contains(cmd, "install 501 "+hash) || !strings.Contains(authorizeScript, "with administrator privileges") {
		t.Fatal("installer lost integrity checks")
	}
	if strings.Index(cmd, "shasum") > strings.Index(cmd, "install 501") || strings.Contains(cmd, "sudo") {
		t.Fatal("unexpected privileged path")
	}
	// Syntax validation only. Do not run any part of the installer.
	shell := exec.Command("/bin/sh", "-n")
	shell.Stdin = strings.NewReader(cmd)
	if e := shell.Run(); e != nil {
		t.Fatal(e)
	}
	if err = RequestInstallService("/tmp/other", "/tmp", "/tmp"); err != installLocation {
		t.Fatal("development build allowed to install", err)
	}
}

func TestMacServiceRevokeBoundary(t *testing.T) {
	digest, hash := strings.Repeat("a", 64), strings.Repeat("c", 40)
	if err := RequestUninstallService(macnet.Core); err != installLocation {
		t.Fatal("development build allowed to revoke", err)
	}
	if _, err := serviceCommand("revoke;", 501, hash, digest); err == nil {
		t.Fatal("unexpected operation allowed")
	}
	if !strings.Contains(revokeScript, "with administrator privileges") || !strings.Contains(revokeScript, "撤销") {
		t.Fatal("revoke must request distinct administrator approval")
	}
	for _, tc := range []struct {
		name    string
		want    error
		prompts int
	}{
		{"busy", macnet.ErrBusy, 0},
		{"unavailable", macnet.ErrUnavailable, 0},
		{"recovery", macnet.ErrPending, 0},
		{"identity", revokeFailure, 0},
		{"malformed", revokeFailure, 0},
		{"replaced", revokeFailure, 0},
		{"cancelled", revokeFailure, 1},
		{"competing lease", macnet.ErrBusy, 1},
		{"late record", macnet.ErrPending, 1},
		{"idle", nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "busy" {
				installMu.Lock()
				defer installMu.Unlock()
			}
			probe := func() error {
				switch tc.name {
				case "busy":
					t.Fatal("competing request allowed")
				case "unavailable":
					return macnet.ErrUnavailable
				case "recovery":
					return macnet.ErrPending
				}
				return nil
			}
			identity := func() (string, error) {
				switch tc.name {
				case "identity":
					return "", macnet.ErrUnavailable
				case "malformed":
					return hash[:39] + ";", nil
				}
				return hash, nil
			}
			verified := false
			verify := func(path, sha string, size int64) error {
				if path != helperSource || sha != digest || size != 0 {
					t.Fatal("revoke helper verification mismatch")
				}
				if tc.name == "replaced" {
					return installFailure
				}
				verified = true
				return nil
			}
			calls := 0
			authorize := func(ctx context.Context, cmd string) error {
				calls++
				_, bounded := ctx.Deadline()
				if !verified || !bounded || !strings.HasSuffix(cmd, "revoke 501 "+hash) ||
					!strings.Contains(cmd, "/usr/bin/shasum -a 256 -c -") || !strings.Contains(cmd, "/usr/bin/codesign --verify --strict") {
					t.Fatal("unexpected revoke command")
				}
				return tc.want
			}
			if err := requestRevoke(501, digest, probe, identity, verify, authorize); err != tc.want || calls != tc.prompts {
				t.Fatalf("got %v with %d prompts", err, calls)
			}
		})
	}
}
