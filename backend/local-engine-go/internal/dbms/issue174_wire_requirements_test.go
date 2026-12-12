package dbms

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// N01: real pgconn performs six fresh native protocol connections: SQL role,
// replication and wrong/absent credentials for both routes. This is consumer
// evidence; TestManagedNativePostgres17 remains independent native acceptance.
func TestS01ManagedWireProof(t *testing.T) {
	w := newS01PGWire(t, "")
	proof, e := VerifyManagedAccess(t.Context(), w.request)
	if e != nil || proof.Binding != w.request.Binding {
		t.Fatal("complete wire control failed", e)
	}
	w.checkClosed(t)
	if w.accepted != 6 || w.closed != 6 || w.replication != 3 || w.roles != 1 || w.alters != 0 {
		t.Fatal("fresh probe inventory changed", w.accepted, w.closed, w.replication, w.roles, w.alters)
	}
	rejected := 0
	for _, event := range w.events {
		if event == "rejected" {
			rejected++
		}
	}
	if rejected != 4 {
		t.Fatal("missing negative route proof", rejected)
	}
}

// N02: permissive/malformed authentication, role and replication evidence
// cannot be confused with native rejection of wrong credentials.
func TestS01ManagedWireRefusals(t *testing.T) {
	for _, fault := range []string{"trust", "unsupported", "role-false", "role-empty", "role-extra", "role-width", "role-error", "role-close", "replication-error", "negative-transport", "negative-code", "negative-severity", "negative-trust"} {
		t.Run(fault, func(t *testing.T) {
			w := newS01PGWire(t, fault)
			proof, e := VerifyManagedAccess(t.Context(), w.request)
			if !errors.Is(e, ErrManagedAccessUnavailable) || !reflect.DeepEqual(proof, ManagedAccessProof{}) {
				t.Fatal("invalid wire evidence granted proof", e)
			}
			if strings.Contains(e.Error(), "private-native-diagnostic-canary") || strings.Contains(e.Error(), w.request.Password) {
				t.Fatal("native diagnostic escaped")
			}
			w.checkClosed(t)
			if w.accepted > 3 || w.alters != 0 {
				t.Fatal("refusal advanced native proof", w.accepted, w.alters)
			}
		})
	}
}

// N03: the exact quiet-settings/ALTER/fresh-proof order is observable over the
// actual wire. Repeating activation must verify the new password without ALTER.
func TestS01ManagedPasswordWireActivation(t *testing.T) {
	for _, already := range []bool{false, true} {
		name := "bootstrap"
		if already {
			name = "already-applied"
		}
		t.Run(name, func(t *testing.T) {
			w := newS01PGWire(t, "")
			if already {
				w.mu.Lock()
				w.password = w.nextPassword
				w.mu.Unlock()
			}
			if e := EnsureManagedPassword(t.Context(), w.request, w.nextPassword); e != nil {
				t.Fatal("password activation control failed", e)
			}
			if e := EnsureManagedPassword(t.Context(), w.request, w.nextPassword); e != nil {
				t.Fatal("verified retry failed", e)
			}
			w.checkClosed(t)
			wantAlters, wantConnections := 1, 20
			if already {
				wantAlters, wantConnections = 0, 12
			}
			if w.alters != wantAlters || w.accepted != wantConnections || w.password != w.nextPassword {
				t.Fatal("activation replayed or lost native proof", w.alters, w.accepted)
			}
			var commands []string
			for _, event := range w.events {
				if event == "quiet" || event == "alter" {
					commands = append(commands, event)
				}
			}
			if !already && !reflect.DeepEqual(commands, []string{"quiet", "alter"}) {
				t.Fatal("maintenance ordering changed", commands)
			}
		})
	}
}

// N04: reached refusal/cancellation returns no successful activation. A lost
// ALTER response can settle on a later fresh proof, never by replaying ALTER.
func TestS01ManagedPasswordWireFailures(t *testing.T) {
	for _, fault := range []string{"old-proof", "maintenance-connect", "maintenance-role", "quiet", "alter-refused", "alter-lost", "final-proof", "fresh-config", "cancel-quiet", "cancel-old-proof"} {
		t.Run(fault, func(t *testing.T) {
			w := newS01PGWire(t, fault)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			w.mu.Lock()
			w.hook = func(event string, n int) {
				if fault == "fresh-config" && event == "rejected" && n == 7 {
					t.Setenv("PGS01_CONFIG_REFUSAL", "blocked")
				}
				if fault == "cancel-quiet" && event == "quiet" || fault == "cancel-old-proof" && event == "role" && n == 2 {
					cancel()
				}
			}
			w.mu.Unlock()
			e := EnsureManagedPassword(ctx, w.request, w.nextPassword)
			if e == nil {
				t.Fatal("failed native activation became success")
			}
			if strings.HasPrefix(fault, "cancel-") {
				if !errors.Is(e, context.Canceled) {
					t.Fatal("cancellation cause lost", e)
				}
			} else if !errors.Is(e, ErrManagedAccessUnavailable) {
				t.Fatal("native error was not masked", e)
			}
			if strings.Contains(e.Error(), "private-native-diagnostic-canary") || strings.Contains(e.Error(), w.nextPassword) {
				t.Fatal("native secret escaped")
			}
			if fault == "alter-lost" || fault == "final-proof" {
				if e := EnsureManagedPassword(t.Context(), w.request, w.nextPassword); e != nil {
					t.Fatal("fresh proof could not settle prior mutation", e)
				}
			}
			w.checkClosed(t)
			wantAlters := 0
			if fault == "alter-refused" || fault == "alter-lost" || fault == "final-proof" {
				wantAlters = 1
			}
			if w.alters != wantAlters {
				t.Fatal("failure replayed or crossed ALTER boundary", w.alters)
			}
		})
	}
}
