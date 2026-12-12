package sqliteconn

import (
	"database/sql/driver"
	"errors"
)

// protectedResult is immutable, with no native access after Exec returns. An
// ordinary metadata error belongs only to its corresponding accessor; metadata
// panic interrupts Exec without granting replay. See the #174 panic design.
type protectedResult struct {
	id, affected       int64
	idErr, affectedErr error
}

func (r *protectedResult) LastInsertId() (int64, error) { return r.id, r.idErr }
func (r *protectedResult) RowsAffected() (int64, error) { return r.affected, r.affectedErr }
func protectedExec(s *faultState, phase string, call func() (driver.Result, error)) (driver.Result, error) {
	return guarded(s, phase, false, func() (driver.Result, error) {
		native, err := call()
		if err != nil {
			return nil, err
		}
		if native == nil {
			return nil, errors.New("SQLite returned nil result")
		}
		r := &protectedResult{}
		_, err = guarded(s, "result-metadata", false, func() (struct{}, error) {
			r.id, r.idErr = native.LastInsertId()
			r.affected, r.affectedErr = native.RowsAffected()
			return struct{}{}, nil
		})
		if err != nil {
			return nil, err
		}
		return r, nil
	})
}
