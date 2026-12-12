package dbms

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgproto3"
)

// N01-N04 in the approved S01 plan: this test-only protocol actor exercises
// the real pgconn consumer. It does not qualify a native PostgreSQL server.
// Protocol: postgresql.org/docs/17/sasl-authentication.html and
// postgresql.org/docs/17/protocol-message-formats.html. Passwords never enter
// observations/errors; only closed command kinds and startup identities do.
type s01PGWire struct {
	mu                                           sync.Mutex
	listener                                     net.Listener
	acceptDone                                   chan struct{}
	wg                                           sync.WaitGroup
	once                                         sync.Once
	connections                                  map[net.Conn]bool
	request                                      ManagedConnection
	password, nextPassword                       string
	fault                                        string
	hook                                         func(string, int)
	accepted, closed, replication, roles, alters int
	events                                       []string
	problems                                     []string
}

// s01CleanPGEnvironment restores every inherited PG* value after the test.
// Empty PG defaults are forbidden by production too, so Setenv alone cannot
// disable them. No user/system environment outside this test process changes.
func s01CleanPGEnvironment(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if ok && strings.HasPrefix(strings.ToUpper(key), "PG") {
			t.Setenv(key, value)
			if e := os.Unsetenv(key); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func newS01PGWire(t *testing.T, fault string) *s01PGWire {
	t.Helper()
	s01CleanPGEnvironment(t)
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	r := managedAccessFixture(t)
	r.Port = uint16(l.Addr().(*net.TCPAddr).Port)
	w := &s01PGWire{listener: l, acceptDone: make(chan struct{}), connections: map[net.Conn]bool{}, request: r, password: r.Password, nextPassword: strings.Repeat("b", 64), fault: fault}
	go func() {
		defer close(w.acceptDone)
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			w.mu.Lock()
			w.connections[c] = true
			w.mu.Unlock()
			w.wg.Add(1)
			go w.serve(c)
		}
	}()
	t.Cleanup(w.Close)
	return w
}

func (w *s01PGWire) Close() {
	w.once.Do(func() {
		_ = w.listener.Close()
		<-w.acceptDone
		w.mu.Lock()
		for c := range w.connections {
			_ = c.Close()
		}
		w.mu.Unlock()
		w.wg.Wait()
	})
}
func (w *s01PGWire) problem(message string) {
	w.mu.Lock()
	w.problems = append(w.problems, message)
	w.mu.Unlock()
}
func (w *s01PGWire) event(kind string, n int) {
	w.mu.Lock()
	w.events = append(w.events, kind)
	hook := w.hook
	w.mu.Unlock()
	if hook != nil {
		hook(kind, n)
	}
}

func (w *s01PGWire) serve(c net.Conn) {
	defer w.wg.Done()
	defer func() { _ = c.Close(); w.mu.Lock(); delete(w.connections, c); w.closed++; w.mu.Unlock() }()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	b := pgproto3.NewBackend(c, c)
	message, e := b.ReceiveStartupMessage()
	if e != nil {
		return
	}
	if _, ok := message.(*pgproto3.CancelRequest); ok {
		return
	}
	startup, ok := message.(*pgproto3.StartupMessage)
	if !ok {
		w.problem("unexpected startup frame")
		return
	}
	w.mu.Lock()
	w.accepted++
	n := w.accepted
	password := w.password
	w.mu.Unlock()
	replication := startup.Parameters["replication"] == "true"
	if startup.Parameters["user"] != w.request.Binding.Username || startup.Parameters["database"] != "postgres" {
		w.problem("startup identity changed")
		return
	}
	for key := range startup.Parameters {
		if key != "user" && key != "database" && key != "replication" {
			w.problem("ambient startup setting admitted")
			return
		}
	}
	if replication {
		w.mu.Lock()
		w.replication++
		w.mu.Unlock()
	}
	w.event("connect", n)
	if w.fault == "old-proof" && n == 2 || w.fault == "maintenance-connect" && n == 8 || w.fault == "final-proof" && n == 9 || w.fault == "negative-transport" && n == 3 {
		return
	}
	if w.fault == "unsupported" {
		b.Send(&pgproto3.AuthenticationCleartextPassword{})
		_ = b.Flush()
		return
	}
	trust := w.fault == "trust" || w.fault == "negative-trust" && n >= 3
	if !trust && !w.authenticate(b, password, n) {
		return
	}
	b.Send(&pgproto3.AuthenticationOk{})
	b.Send(&pgproto3.ParameterStatus{Name: "server_version", Value: "17.0"})
	b.Send(&pgproto3.BackendKeyData{ProcessID: uint32(n), SecretKey: []byte{0, 0, byte(n >> 8), byte(n)}})
	b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
	if b.Flush() != nil {
		return
	}
	parsed := false
	for {
		m, e := b.Receive()
		if e != nil {
			return
		}
		switch m := m.(type) {
		case *pgproto3.Terminate:
			return
		case *pgproto3.Parse:
			if !strings.HasPrefix(m.Query, "SELECT current_user = $1 AND session_user = $1 AND EXISTS (") || !strings.Contains(m.Query, "rolcanlogin AND rolsuper") {
				w.problem("unexpected parameterized statement")
				return
			}
			parsed = true
			b.Send(&pgproto3.ParseComplete{})
		case *pgproto3.Bind:
			if !parsed || len(m.Parameters) != 1 || string(m.Parameters[0]) != w.request.Binding.Username {
				w.problem("role evidence parameter changed")
				return
			}
			b.Send(&pgproto3.BindComplete{})
		case *pgproto3.Describe:
			b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("role_ok"), DataTypeOID: 16, DataTypeSize: 1, TypeModifier: -1}}})
		case *pgproto3.Execute:
			w.mu.Lock()
			w.roles++
			w.mu.Unlock()
			w.event("role", n)
			if w.fault == "role-error" {
				s01PGError(b, "ERROR", "XX000")
				break
			}
			if w.fault != "role-empty" {
				value := []byte("t")
				if w.fault == "role-false" || w.fault == "maintenance-role" && n == 8 {
					value = []byte("f")
				}
				values := [][]byte{value}
				if w.fault == "role-width" {
					values = append(values, []byte("t"))
				}
				b.Send(&pgproto3.DataRow{Values: values})
				if w.fault == "role-extra" {
					b.Send(&pgproto3.DataRow{Values: values})
				}
			}
			if w.fault == "role-close" {
				s01PGError(b, "ERROR", "XX000")
			} else {
				b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
			}
		case *pgproto3.Sync:
			b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		case *pgproto3.Query:
			switch {
			case m.String == "IDENTIFY_SYSTEM":
				if !replication {
					w.problem("replication command used SQL route")
					return
				}
				w.event("identify", n)
				if w.fault == "replication-error" {
					s01PGError(b, "ERROR", "XX000")
				} else {
					b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("systemid"), DataTypeOID: 25, DataTypeSize: -1, TypeModifier: -1}}})
					b.Send(&pgproto3.DataRow{Values: [][]byte{[]byte("owned-system")}})
					b.Send(&pgproto3.CommandComplete{CommandTag: []byte("IDENTIFY_SYSTEM")})
				}
			case m.String == "SET log_statement='none'; SET log_min_error_statement='panic'; SET log_min_messages='panic'; SET password_encryption='scram-sha-256'":
				w.event("quiet", n)
				if w.fault == "quiet" {
					s01PGError(b, "ERROR", "XX000")
				} else {
					b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SET")})
				}
			case m.String == `ALTER ROLE "`+w.request.Binding.Username+`" PASSWORD '`+w.nextPassword+`'`:
				w.mu.Lock()
				w.alters++
				if w.fault != "alter-refused" {
					w.password = w.nextPassword
				}
				w.mu.Unlock()
				w.event("alter", n)
				if w.fault == "alter-refused" || w.fault == "alter-lost" {
					s01PGError(b, "ERROR", "XX000")
				} else {
					b.Send(&pgproto3.CommandComplete{CommandTag: []byte("ALTER ROLE")})
				}
			default:
				w.problem("unexpected maintenance statement")
				return
			}
			b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		default:
			w.problem("unexpected frontend frame")
			return
		}
		if b.Flush() != nil {
			return
		}
	}
}

// authenticate validates the client's actual SCRAM proof and returns a proper
// server signature. It never accepts a missing/wrong password by construction.
func (w *s01PGWire) authenticate(b *pgproto3.Backend, password string, n int) bool {
	_ = b.SetAuthType(pgproto3.AuthTypeSASL)
	b.Send(&pgproto3.AuthenticationSASL{AuthMechanisms: []string{"SCRAM-SHA-256"}})
	if b.Flush() != nil {
		return false
	}
	m, e := b.Receive()
	if e != nil {
		return false
	}
	first, ok := m.(*pgproto3.SASLInitialResponse)
	if !ok || first.AuthMechanism != "SCRAM-SHA-256" {
		w.problem("unexpected SASL mechanism")
		return false
	}
	parts := strings.SplitN(string(first.Data), ",,", 2)
	if len(parts) != 2 || parts[0] != "n" {
		w.problem("unexpected channel binding header")
		return false
	}
	bare := parts[1]
	nonce := ""
	for _, part := range strings.Split(bare, ",") {
		if strings.HasPrefix(part, "r=") {
			nonce = strings.TrimPrefix(part, "r=")
		}
	}
	if nonce == "" {
		w.problem("missing SCRAM nonce")
		return false
	}
	salt := []byte("owned-s01-salt")
	serverFirst := "r=" + nonce + "s01servernonce,s=" + base64.StdEncoding.EncodeToString(salt) + ",i=4096"
	_ = b.SetAuthType(pgproto3.AuthTypeSASLContinue)
	b.Send(&pgproto3.AuthenticationSASLContinue{Data: []byte(serverFirst)})
	if b.Flush() != nil {
		return false
	}
	m, e = b.Receive()
	if e != nil {
		return false
	}
	final, ok := m.(*pgproto3.SASLResponse)
	if !ok {
		w.problem("missing SCRAM final")
		return false
	}
	without, proofText, ok := strings.Cut(string(final.Data), ",p=")
	if !ok || without != "c=biws,r="+nonce+"s01servernonce" {
		w.problem("SCRAM transcript changed")
		return false
	}
	proof, e := base64.StdEncoding.DecodeString(proofText)
	if e != nil {
		w.problem("malformed SCRAM proof")
		return false
	}
	salted, e := pbkdf2.Key(sha256.New, password, salt, 4096, 32)
	if e != nil {
		w.problem("invalid owned SCRAM parameters")
		return false
	}
	auth := bare + "," + serverFirst + "," + without
	clientKey := s01PGHMAC(salted, []byte("Client Key"))
	stored := sha256.Sum256(clientKey)
	signature := s01PGHMAC(stored[:], []byte(auth))
	expected := make([]byte, len(clientKey))
	for i := range expected {
		expected[i] = clientKey[i] ^ signature[i]
	}
	if !hmac.Equal(proof, expected) {
		w.event("rejected", n)
		severity, code := "FATAL", "28P01"
		if w.fault == "negative-code" {
			code = "28000"
		}
		if w.fault == "negative-severity" {
			severity = "ERROR"
		}
		s01PGError(b, severity, code)
		_ = b.Flush()
		return false
	}
	w.event("authenticated", n)
	serverKey := s01PGHMAC(salted, []byte("Server Key"))
	b.Send(&pgproto3.AuthenticationSASLFinal{Data: []byte("v=" + base64.StdEncoding.EncodeToString(s01PGHMAC(serverKey, []byte(auth))))})
	return true
}

func s01PGHMAC(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write(data)
	return h.Sum(nil)
}
func s01PGError(b *pgproto3.Backend, severity, code string) {
	b.Send(&pgproto3.ErrorResponse{Severity: severity, SeverityUnlocalized: severity, Code: code, Message: "private-native-diagnostic-canary"})
}

func (w *s01PGWire) checkClosed(t *testing.T) {
	t.Helper()
	w.Close()
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.connections) != 0 || len(w.problems) != 0 {
		t.Fatal("wire fixture contract failed", fmt.Sprint(w.problems))
	}
}
