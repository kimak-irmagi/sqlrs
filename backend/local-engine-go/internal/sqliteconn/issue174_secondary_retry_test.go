package sqliteconn

import (
	"database/sql/driver"
	"fmt"
	"testing"
)

// BP09/BP18: even SQL's explicit Rows.Close frame must not return a secondary
// retry signal after the owner's primary business driver panic was captured.
func TestIssue174SecondaryCleanupRetrySignal(t *testing.T) {
	for i, signal := range []error{driver.ErrBadConn, driver.ErrSkip, fmt.Errorf("wrapped cleanup: %w", driver.ErrBadConn), fmt.Errorf("wrapped cleanup: %w", driver.ErrSkip)} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			db, _, source := bpDatabase(t)
			conn, err := db.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			lease, err := ObserveFault(conn)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := conn.QueryContext(t.Context(), "SELECT value FROM effects")
			if err != nil {
				t.Fatal(err)
			}
			marker := &struct{}{}
			source.arm("exec", false, marker)
			_, err = conn.ExecContext(t.Context(), "UPDATE effects SET value=value+1")
			bpInterruption(t, err)
			source.rowsCloseError = signal
			bpInterruption(t, rows.Close())
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			var got any
			func() { defer func() { got = recover() }(); lease.Repanic() }()
			if got != marker || source.closes != 1 || source.executions != 0 || db.Stats().InUse != 0 {
				t.Fatal("secondary retry displaced original owner", got == marker, source.closes, source.executions)
			}
		})
	}
}
