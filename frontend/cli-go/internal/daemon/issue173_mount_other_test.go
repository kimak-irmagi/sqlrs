//go:build !windows

package daemon

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// P03 preserves non-Windows refusal, context, diagnostics and the absence of
// host attachment even when a VHDX locator is supplied. See the approved
// issue173-coverage-boundary-amendment-2026-12-08.md.
func TestIssue173NonWindowsMountRefusal(t *testing.T) {
	for _, mode := range []string{"start-cause", "start-logs", "mismatch-logs"} {
		t.Run(mode, func(t *testing.T) {
			previousWSL, previousHost := runWSLCommandFn, runHostCommandFn
			t.Cleanup(func() { runWSLCommandFn, runHostCommandFn = previousWSL, previousHost })
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cause := errors.New("mount start refused")
			var calls [][]string
			hostCalls := 0
			runHostCommandFn = func(context.Context, ...string) (string, error) {
				hostCalls++
				t.Error("non-Windows refusal attempted host attach")
				return "", cause
			}
			runWSLCommandFn = func(actual context.Context, distro string, args ...string) (string, error) {
				if actual != ctx || distro != "Ubuntu" {
					t.Fatal("command lost original context or distribution")
				}
				calls = append(calls, append([]string(nil), args...))
				switch args[0] {
				case "systemctl":
					if args[1] == "is-active" {
						if mode == "mismatch-logs" {
							return "active\n", nil
						}
						return "inactive\n", cause
					}
					return "", cause
				case "nsenter":
					return "ext4\n", nil
				case "journalctl":
					if mode == "start-cause" {
						return "", nil
					}
					return "mount tail\n", nil
				default:
					t.Fatal("unexpected command", args)
					return "", cause
				}
			}
			err := ensureWSLStoreMount(ctx, ConnectOptions{
				WSLDistro: "Ubuntu", EngineStoreDir: " /mnt/sqlrs/store ",
				WSLMountUnit: " sqlrs-state-store.mount ", WSLMountFSType: " btrfs ",
				WSLVHDXPath: `C:\private\store.vhdx`,
			})
			want := [][]string{
				{"systemctl", "is-active", "sqlrs-state-store.mount"},
				{"systemctl", "start", "--no-block", "sqlrs-state-store.mount"},
				{"journalctl", "-u", "sqlrs-state-store.mount", "-n", "20", "--no-pager"},
			}
			message := cause.Error()
			if mode == "start-cause" && !errors.Is(err, cause) {
				t.Fatal("original start cause lost", err)
			}
			if mode == "start-logs" {
				message += "\nmount tail"
			}
			if mode == "mismatch-logs" {
				want[1] = []string{"nsenter", "-t", "1", "-m", "--", "findmnt", "-n", "-o", "FSTYPE", "-T", "/mnt/sqlrs/store"}
				message = "WSL store mount is ext4, expected btrfs\nmount tail"
			}
			if err == nil || err.Error() != message || hostCalls != 0 || !reflect.DeepEqual(calls, want) {
				t.Fatal("refusal changed diagnostics, command order or attachment policy", err, calls, hostCalls)
			}
		})
	}
}
