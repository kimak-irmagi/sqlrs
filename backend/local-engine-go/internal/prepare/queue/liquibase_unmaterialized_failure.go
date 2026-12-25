package queue

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
)

// RetireUnmaterializedLiquibaseFailureSession closes only an admitted session
// whose physical creation never began. Callers continuously own the job; the
// mandatory verifier observes names and the clone directory outside SQL. This
// grants no cleanup of attributed resources and creates no child/attempt proof.
// Requirements: issue171 delivery plan section 4B, B06/JF05.
func (s *SQLiteStore) RetireUnmaterializedLiquibaseFailureSession(ctx context.Context, intent FinalizationSnapshot, expected LiquibaseSessionRecord, verify func(context.Context, LiquibaseSessionRecord, ClonePlan) error, at string) error {
	if s == nil || s.db == nil || verify == nil || !validFinalizationUTC(at) {
		return ErrLiquibaseFinalization
	}
	before, err := s.LoadLiquibaseFailureOwners(ctx, intent)
	if err != nil {
		return err
	}
	session, clone, err := unmaterializedFailureOwner(before, expected)
	if err != nil {
		return err
	}
	// Retirement history alone never permits physical effects again.
	if session.RetiredAt != nil {
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err := checkUnmaterializedFailureRows(ctx, tx, session, clone, intent, true); err != nil {
			return err
		}
		return tx.Commit()
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	err = checkUnmaterializedFailureRows(ctx, tx, session, clone, intent, false)
	if err == nil {
		err = tx.Commit()
	}
	_ = tx.Rollback()
	if err != nil {
		return err
	}
	if err := verify(ctx, session, clone.Plan); err != nil {
		return err
	}
	_, err = withFinalization(ctx, s, func(f *finalizationConnection) (struct{}, error) {
		current, err := loadLiquibaseFailureOwnersTx(ctx, f.tx, intent)
		if err != nil {
			return struct{}{}, err
		}
		if !reflect.DeepEqual(before, current) {
			return struct{}{}, ErrLiquibaseFinalization
		}
		if err := checkUnmaterializedFailureRows(ctx, f.tx, session, clone, intent, false); err != nil {
			return struct{}{}, err
		}
		scope, observation := unmaterializedFailureDigests(intent, session, clone.Plan, at)
		_, err = f.tx.ExecContext(ctx, `INSERT INTO prepare_liquibase_session_disposals
  (session_id,reason,authority_ref,requested_at,runner_id,db_runtime_id,nonstart_basis,nonstart_scope_digest,nonstart_observation_digest,nonstart_observed_at)
  VALUES(?,'proven_nonstart',?,?,NULL,NULL,'session_uninvoked',?,?,?)`, session.SessionID, session.SessionID, at, scope, observation, at)
		if err != nil {
			return struct{}{}, err
		}
		for _, column := range []string{"db_absent_at", "runner_absent_at"} {
			result, err := f.tx.ExecContext(ctx, `UPDATE prepare_liquibase_session_disposals SET `+column+`=? WHERE session_id=? AND `+column+` IS NULL`, at, session.SessionID)
			if err != nil {
				return struct{}{}, err
			}
			if err := oneRowChanged(result); err != nil {
				return struct{}{}, err
			}
		}
		result, err := f.tx.ExecContext(ctx, `UPDATE prepare_clones SET phase='released' WHERE clone_id=? AND job_id=? AND phase='allocated' AND db_runtime_id IS NULL`, clone.Plan.ID, session.JobID)
		if err != nil {
			return struct{}{}, err
		}
		if err := oneRowChanged(result); err != nil {
			return struct{}{}, err
		}
		result, err = f.tx.ExecContext(ctx, `UPDATE prepare_liquibase_sessions SET runner_phase='retired',db_phase='stopped',retired_at=?,cursor_image_id=NULL,cursor_state_id=NULL WHERE `+liquibaseSessionIdentityPredicate+` AND runner_phase='planned' AND runner_id IS NULL AND retired_at IS NULL`, append([]any{at}, sessionIdentityArgs(session)...)...)
		if err != nil {
			return struct{}{}, err
		}
		if err := oneRowChanged(result); err != nil {
			return struct{}{}, err
		}
		wanted, err := loadLiquibaseFailureOwnersTx(ctx, f.tx, intent)
		if err != nil {
			return struct{}{}, err
		}
		afterSession, afterClone, err := unmaterializedFailureOwner(wanted, expected)
		if err != nil || afterSession.RetiredAt == nil {
			return struct{}{}, ErrLiquibaseFinalization
		}
		if err := checkUnmaterializedFailureRows(ctx, f.tx, afterSession, afterClone, intent, true); err != nil {
			return struct{}{}, err
		}
		err = f.commit(func(c context.Context, t *sql.Tx) (bool, error) {
			observed, err := loadLiquibaseFailureOwnersTx(c, t, intent)
			if err != nil {
				return false, err
			}
			done := reflect.DeepEqual(observed, wanted)
			if !done && !reflect.DeepEqual(observed, before) {
				return false, ErrLiquibaseFinalization
			}
			actual, actualClone, err := unmaterializedFailureOwner(observed, expected)
			if err != nil {
				return false, err
			}
			if err := checkUnmaterializedFailureRows(c, t, actual, actualClone, intent, done); err != nil {
				return false, err
			}
			return done, nil
		})
		return struct{}{}, err
	})
	return err
}

// unmaterializedFailureOwner rejects even retired managed operations: a known
// creation history belongs to a different disposal route, never to nonstart.
func unmaterializedFailureOwner(o LiquibaseFailureOwners, expected LiquibaseSessionRecord) (LiquibaseSessionRecord, LiquibaseFailureClone, error) {
	var s LiquibaseSessionRecord
	var c LiquibaseFailureClone
	for _, item := range o.Sessions {
		if item.SessionID == expected.SessionID {
			s = item
		}
	}
	for _, item := range o.Clones {
		if item.Plan.ID == s.CloneID {
			c = item
		}
	}
	same := s
	same.RunnerPhase = expected.RunnerPhase
	same.DBPhase = expected.DBPhase
	same.RetiredAt = expected.RetiredAt
	same.CursorKind = expected.CursorKind
	same.CursorID = expected.CursorID
	if !reflect.DeepEqual(same, expected) || s.JobID != o.Intent.JobID || s.RunnerID != "" || s.CursorPosition != s.StartPosition || c.Plan.ID == "" || c.DBRuntimeID != "" || c.Plan.SourceKind != s.StartKind || (s.StartKind == "state" && c.Plan.SourceStateID != s.StartID) || (s.StartKind == "image" && c.Plan.SourceImageID != s.StartID) {
		return s, c, ErrLiquibaseFinalization
	}
	if s.RetiredAt == nil {
		if s.RunnerPhase != "planned" || c.Phase != "allocated" || (s.DBPhase != "running" && s.DBPhase != "stopped") || s.CursorKind != s.StartKind || s.CursorID != s.StartID {
			return s, c, ErrLiquibaseFinalization
		}
	} else if s.RunnerPhase != "retired" || s.DBPhase != "stopped" || c.Phase != "released" || s.CursorKind != "" || s.CursorID != "" {
		return s, c, ErrLiquibaseFinalization
	}
	for _, a := range o.Attempts {
		if a.Record.CloneID == s.CloneID {
			return s, c, ErrLiquibaseFinalization
		}
	}
	for _, i := range o.Invocations {
		if i.Record.SessionID == s.SessionID {
			return s, c, ErrLiquibaseFinalization
		}
	}
	for _, r := range o.Restores {
		if r.SessionID == s.SessionID {
			return s, c, ErrLiquibaseFinalization
		}
	}
	for _, op := range o.Operations {
		if failureOperationMatchesClone(op.Target, op.Ref, c.Plan) {
			return s, c, ErrLiquibaseFinalization
		}
	}
	return s, c, nil
}

// The scope binds the selected failure and immutable original session/clone.
// The observation records only all-three-absent, not permission to stop/delete.
func unmaterializedFailureDigests(i FinalizationSnapshot, s LiquibaseSessionRecord, c ClonePlan, at string) (string, string) {
	s.RunnerPhase = "planned"
	s.DBPhase = "running"
	s.RetiredAt = nil
	s.CursorKind = s.StartKind
	s.CursorID = s.StartID
	raw, _ := json.Marshal(struct {
		Version, Outcome string
		Session          LiquibaseSessionRecord
		Clone            ClonePlan
	}{"lb-unmaterialized-failure-v1", i.Digest, s, c})
	scope := commonEvidenceDigest(string(raw))
	raw, _ = json.Marshal([]any{"lb-unmaterialized-absence-v1", scope, at, true, true, true})
	return scope, commonEvidenceDigest(string(raw))
}

// Read the nullable-ID disposal separately; the existing materialized-session
// reader remains strict about physical IDs and child-backed nonstart evidence.
func checkUnmaterializedFailureRows(ctx context.Context, tx *sql.Tx, s LiquibaseSessionRecord, c LiquibaseFailureClone, i FinalizationSnapshot, retired bool) error {
	var extra int
	err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM prepare_liquibase_capture_slots WHERE session_id=?)+(SELECT count(*) FROM prepare_liquibase_capture_retirements WHERE session_id=?)+(SELECT count(*) FROM prepare_liquibase_session_readiness WHERE session_id=?)`, s.SessionID, s.SessionID, s.SessionID).Scan(&extra)
	if err != nil {
		return err
	}
	if extra != 0 {
		return ErrLiquibaseFinalization
	}
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT json_array(reason,authority_ref,requested_at,runner_id,db_runtime_id,db_absent_at,runner_absent_at,nonstart_basis,nonstart_scope_digest,nonstart_observation_digest,nonstart_observed_at,handoff_job_id,handoff_instance_id,handoff_state_id,handoff_operation_ref,handoff_runtime_dir,handoff_outcome_digest) FROM prepare_liquibase_session_disposals WHERE session_id=?`, s.SessionID).Scan(&raw)
	if !retired {
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		return ErrLiquibaseFinalization
	}
	if err != nil || s.RetiredAt == nil || !validFinalizationUTC(*s.RetiredAt) {
		return ErrLiquibaseFinalization
	}
	at := *s.RetiredAt
	scope, observation := unmaterializedFailureDigests(i, s, c.Plan, at)
	want, _ := json.Marshal([]any{"proven_nonstart", s.SessionID, at, nil, nil, at, at, "session_uninvoked", scope, observation, at, nil, nil, nil, nil, nil, nil})
	if raw != string(want) {
		return ErrLiquibaseFinalization
	}
	return nil
}
