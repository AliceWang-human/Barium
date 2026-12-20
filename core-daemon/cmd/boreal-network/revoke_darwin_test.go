//go:build darwin && mac_release

package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/hacrubin/hacbox/core-daemon/internal/macnet"
)

// Every privileged operation is a fake. Use an anonymous pipe to observe
// lease lifetime, never the system launchd domain or the service socket.
func TestMacRevokeJob(t *testing.T) {
	const staged = "staged fixture"
	hash := strings.Repeat("a", 40)
	broken := errors.New("fixture failure")
	for _, tc := range []struct {
		fail  string
		want  error
		calls string
	}{
		{"busy", macnet.ErrBusy, ""},
		{"record", macnet.ErrPending, ""},
		{"inspect", macnet.ErrPending, ""},
		{"owner", macnet.ErrUnavailable, ""},
		{"identity", macnet.ErrUnavailable, ""},
		{"replaced", macnet.ErrUnavailable, ""},
		{"unreadable", macnet.ErrUnavailable, ""},
		{"missing", macnet.ErrUnavailable, ""},
		{"bootout", broken, "bootout"},
		{"wait", broken, "bootout wait"},
		{"plist", broken, "bootout wait plist bootstrap"},
		{"helper", broken, "bootout wait plist helper restore bootstrap"},
		{"rollback", broken, "bootout wait plist helper restore"},
		{"", nil, "bootout wait plist helper"},
	} {
		t.Run("deny_or_revoke_"+tc.fail, func(t *testing.T) {
			lease, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer lease.Close()
			defer w.Close()
			var calls []string
			record := func(name string) error {
				if _, err := lease.Stat(); err != nil {
					t.Fatal("lease released before operation", name)
				}
				calls = append(calls, name)
				if tc.fail == name || tc.fail == "rollback" && (name == "helper" || name == "restore") {
					return broken
				}
				return nil
			}
			ops := revokeOps{
				lock: func() (*os.File, error) {
					if tc.fail == "busy" {
						return nil, macnet.ErrBusy
					}
					return lease, nil
				},
				pending: func(dir string) (bool, error) {
					if dir != stateDir || tc.fail == "busy" {
						t.Fatal("unsafe inspection")
					}
					if tc.fail == "inspect" {
						return false, broken
					}
					return tc.fail == "record", nil
				},
				read: func(path string) ([]byte, error) {
					switch path {
					case plist:
						switch tc.fail {
						case "owner":
							return job(502, hash), nil
						case "identity":
							return job(501, strings.Repeat("c", 40)), nil
						}
						return job(501, hash), nil
					case staged:
						if tc.fail == "missing" {
							return nil, nil
						}
					case macnet.Tool:
						if tc.fail == "replaced" {
							return []byte("new version"), nil
						}
						if tc.fail == "unreadable" {
							return nil, broken
						}
					default:
						t.Fatal("unexpected read", path)
					}
					return []byte("helper"), nil
				},
				ctl: func(args ...string) error {
					switch strings.Join(args, " ") {
					case "bootout system/" + macnet.Label, "bootstrap system " + plist:
						return record(args[0])
					}
					t.Fatalf("unexpected launchctl arguments %q", args)
					return broken
				},
				wait: func() error { return record("wait") },
				remove: func(path string) error {
					switch path {
					case plist:
						return record("plist")
					case macnet.Tool:
						return record("helper")
					}
					t.Fatal("unexpected removal", path)
					return broken
				},
				restore: func(path string, data []byte, mode os.FileMode) error {
					if path != plist || mode != 0644 || !bytes.Equal(data, job(501, hash)) {
						t.Fatal("wrong rollback")
					}
					return record("restore")
				},
			}
			got := revokeJob(501, hash, staged, ops)
			if !errors.Is(got, tc.want) || strings.Join(calls, " ") != tc.calls {
				t.Fatal("unexpected revoke result", got, calls)
			}
			if _, err := lease.Stat(); tc.fail != "busy" && !errors.Is(err, os.ErrClosed) {
				t.Fatal("lease leaked")
			}
		})
	}
}
