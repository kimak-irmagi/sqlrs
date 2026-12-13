package sqliteconn

import (
	"context"
	"database/sql/driver"
	"errors"
)

// managedConnector protects configuration before publication, unlike the
// retained bare connector used by the existing observation contract. Both own
// exactly one physical opening per Connect. See the #174 panic boundary design.
type managedConnector struct {
	path     string
	source   driver.Driver
	reporter closeReporter
}

func newManagedConnector(path string, source driver.Driver, reporter closeReporter) driver.Connector {
	return &managedConnector{path, source, reporter}
}
func (c *managedConnector) Driver() driver.Driver { return c.source }
func (c *managedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s := newFaultState()
	native, err := guarded(s, "open", false, func() (driver.Conn, error) { return c.source.Open(c.path) })
	if err != nil {
		if native != nil {
			_ = guardedError(s, "close", true, native.Close)
		}
		return nil, acquisitionError(s, err)
	}
	if native == nil {
		return nil, errors.New("SQLite driver returned nil connection")
	}
	observed := newObservedConn(native, c.reporter)
	if err := requireManagedCapabilities(native); err != nil {
		_ = guardedError(s, "close", true, observed.Close)
		return nil, err
	}
	physical, err := protectPhysical(native, s)
	if err != nil {
		_ = guardedError(s, "close", true, observed.Close)
		return nil, err
	}
	physical.native = observed
	// Retain configuration panic through Close until the acquiring owner gets
	// its one-shot ticket; no SQL borrower/observer exists at this stage.
	lease := &FaultLease{state: s}
	s.lease = lease
	refuse := func(cause error) (driver.Conn, error) {
		closeErr := physical.Close()
		result := acquisitionError(s, cause)
		lease.Release()
		if !errors.Is(result, ErrDriverInterrupted) {
			result = errors.Join(result, ctx.Err(), closeErr)
		}
		return nil, result
	}
	if err := ctx.Err(); err != nil {
		return refuse(err)
	}
	for _, setting := range []struct {
		name, value string
		expected    int64
	}{{"foreign_keys", "ON", 1}, {"busy_timeout", "0", 0}, {"read_uncommitted", "0", 0}} {
		if err := ctx.Err(); err != nil {
			return refuse(err)
		}
		if _, err := physical.ExecContext(ctx, "PRAGMA "+setting.name+"="+setting.value, nil); err != nil {
			return refuse(err)
		}
		if err := verify(ctx, physical, setting.name, setting.expected); err != nil {
			return refuse(err)
		}
	}
	if err := ctx.Err(); err != nil {
		return refuse(err)
	}
	lease.Release()
	return physical, nil
}
