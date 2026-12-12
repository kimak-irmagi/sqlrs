package sqliteconn

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync"
)

// ErrDriverInterrupted is deliberately distinct from SQL's retry/fallback
// signals. Requirements: issue174-sqlite-driver-panic-boundary-2026-11-19.
var ErrDriverInterrupted = errors.New("SQLite driver operation interrupted")

type interruptedError struct {
	phase  string
	ticket *acquisitionTicket
}

func (e *interruptedError) Error() string { return "SQLite driver operation interrupted: " + e.phase }
func (e *interruptedError) Unwrap() error { return ErrDriverInterrupted }

// Format prevents even %#v from exposing a private acquisition payload.
func (e *interruptedError) Format(s fmt.State, _ rune) { _, _ = io.WriteString(s, e.Error()) }

type acquisitionTicket struct {
	mu    sync.Mutex
	value any
}

// RepanicAcquisition consumes only the pre-observer factory fallback. Domain
// operations must use their independent FaultLease instead of error transport.
func RepanicAcquisition(err error) {
	var interrupted *interruptedError
	if !errors.As(err, &interrupted) || interrupted.ticket == nil {
		return
	}
	ticket := interrupted.ticket
	ticket.mu.Lock()
	value := ticket.value
	ticket.value = nil
	ticket.mu.Unlock()
	if value != nil {
		panic(value)
	}
}

type faultState struct {
	mu                               sync.Mutex
	cond                             *sync.Cond
	active                           int
	interrupted, business, secondary bool
	phase                            string
	value                            any
	lease                            *FaultLease
}

func newFaultState() *faultState { s := &faultState{}; s.cond = sync.NewCond(&s.mu); return s }

// FaultSnapshot is independent metadata. It conveys neither driver access nor
// transaction cleanliness, native-close completion, or a recovered panic value.
type FaultSnapshot struct {
	Interrupted, Business, Secondary bool
	Phase                            string
}

func (s *faultState) snapshot() FaultSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return FaultSnapshot{s.interrupted, s.business, s.secondary, s.phase}
}
func (s *faultState) capture(phase string, cleanup bool, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.interrupted {
		s.secondary = true
		return
	}
	s.interrupted, s.business, s.phase, s.value = true, !cleanup, phase, value
}

// guarded returns through database/sql normally even when native code panics.
// Cleanup may access existing ownership; tainted business calls never do I/O.
func guarded[T any](s *faultState, phase string, cleanup bool, call func() (T, error)) (value T, err error) {
	s.mu.Lock()
	if s.interrupted && !cleanup {
		s.mu.Unlock()
		return value, &interruptedError{phase: phase}
	}
	s.active++
	s.mu.Unlock()
	returned := false
	defer func() {
		if !returned {
			original := recover()
			s.capture(phase, cleanup, original)
			var zero T
			value = zero
			err = &interruptedError{phase: phase}
		}
		s.mu.Lock()
		s.active--
		s.cond.Broadcast()
		s.mu.Unlock()
	}()
	value, err = call()
	// A cleanup method can return a native retry sentinel after a different
	// driver call already panicked. Never leak that secondary permission back
	// through an active SQL frame, including explicit Rows.Close.
	if err != nil && s.snapshot().Interrupted && (errors.Is(err, driver.ErrBadConn) || errors.Is(err, driver.ErrSkip)) {
		err = &interruptedError{phase: phase}
	}
	returned = true
	return
}
func guardedError(s *faultState, phase string, cleanup bool, call func() error) error {
	_, err := guarded(s, phase, cleanup, func() (struct{}, error) { return struct{}{}, call() })
	return err
}

// FaultLease is the exclusive owner's independent panic observation. Finish
// runs after cleanup/retirement, outside SQL frames, and never owns native I/O.
type FaultLease struct {
	state *faultState
	once  sync.Once
}

func (l *FaultLease) Snapshot() FaultSnapshot { return l.state.snapshot() }
func (l *FaultLease) take() any {
	var value any
	l.once.Do(func() {
		s := l.state
		s.mu.Lock()
		defer s.mu.Unlock()
		for s.active != 0 {
			s.cond.Wait()
		}
		if s.lease == l {
			value = s.value
			s.value = nil
			s.lease = nil
		}
	})
	return value
}

// Release clears retained payloads after a healthy or secondary-only result.
func (l *FaultLease) Release() { _ = l.take() }

// Repanic consumes the original value once, after the owner finishes cleanup.
func (l *FaultLease) Repanic() {
	if value := l.take(); value != nil {
		panic(value)
	}
}
func (l *FaultLease) Format(s fmt.State, _ rune) {
	_, _ = io.WriteString(s, "SQLite fault observation")
}

// ObserveFault attaches before the caller starts SQL. Raw only extracts state;
// neither this function nor the returned lease invokes the native driver.
func ObserveFault(conn *sql.Conn) (*FaultLease, error) {
	if conn == nil {
		return nil, errors.New("nil SQLite connection for fault observation")
	}
	var lease *FaultLease
	err := conn.Raw(func(v any) error {
		c, ok := v.(*protectedConn)
		if !ok {
			return ErrCloseObservationUnsupported
		}
		s := c.state
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.lease != nil {
			return errors.New("SQLite fault observation already owned")
		}
		lease = &FaultLease{state: s}
		s.lease = lease
		return nil
	})
	return lease, err
}

type protectedConnector struct {
	source       driver.Connector
	nativeDriver driver.Driver
}

// ProtectConnector must precede sql.OpenDB; an existing pool cannot be
// retrofitted. Returned factory errors use a one-shot pre-observer ticket.
func ProtectConnector(source driver.Connector) (result driver.Connector, err error) {
	if source == nil {
		return nil, errors.New("nil SQLite source connector")
	}
	s := newFaultState()
	native, err := guarded(s, "driver", false, func() (driver.Driver, error) { return source.Driver(), nil })
	if err != nil {
		return nil, acquisitionError(s, err)
	}
	if native == nil {
		return nil, errors.New("nil SQLite source driver")
	}
	return &protectedConnector{source: source, nativeDriver: native}, nil
}
func (c *protectedConnector) Driver() driver.Driver { return c.nativeDriver }
func (c *protectedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	s := newFaultState()
	native, err := guarded(s, "connect", false, func() (driver.Conn, error) { return c.source.Connect(ctx) })
	if err != nil {
		if native != nil {
			_ = guardedError(s, "close", true, native.Close)
		}
		return nil, acquisitionError(s, err)
	}
	if native == nil {
		return nil, errors.New("SQLite connector returned nil connection")
	}
	if existing, ok := native.(*protectedConn); ok {
		return existing, nil
	}
	result, err := protectPhysical(native, s)
	if err != nil {
		_ = guardedError(s, "close", true, native.Close)
		return nil, err
	}
	return result, nil
}
func acquisitionError(s *faultState, ordinary error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.interrupted && errors.Is(ordinary, ErrDriverInterrupted) {
		value := s.value
		s.value = nil
		return &interruptedError{phase: s.phase, ticket: &acquisitionTicket{value: value}}
	}
	return ordinary
}
