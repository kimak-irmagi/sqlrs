package queue

import (
	"context"
	"database/sql"
	_ "embed"
	"strings"
)

// Only the planned-to-retired branch has an alternate authority. All
// predecessor conditions and the shared ownership checks remain in force.
// Requirements: issue171-b-handoff-review-2026-12-25, BG1-BG3.
//
//go:embed assets/liquibase-cancelled-successor.sql
var cancelledSuccessorAuthority string

// Build a caller-owned target from the pinned #89 source. Reject mixed
// catalogs by comparing all definitions together, never trigger by trigger.
func cancelledSuccessorDDL(o mainPathObject) string {
	original := mainPathStatement(o)
	switch o.Name {
	case "prepare_liquibase_session_cursor_guard", "prepare_liquibase_session_db_phase_guard", "prepare_liquibase_session_retirement_guard", "prepare_liquibase_session_runner_phase_guard":
		const start = "AND EXISTS(SELECT 1 FROM prepare_liquibase_job_finalizations selected JOIN prepare_jobs j"
		const end = "AND EXISTS(SELECT 1 FROM prepare_clones c WHERE c.clone_id=OLD.clone_id"
		sql := strings.Replace(original, start, "AND ("+strings.TrimPrefix(start, "AND "), 1)
		return strings.Replace(sql, "\n"+end, " OR "+strings.TrimSpace(strings.ReplaceAll(cancelledSuccessorAuthority, "\r\n", "\n"))+")\n"+end, 1)
	}
	return original
}

func currentMainPath(a mainPathArtifact) mainPathArtifact {
	a.Objects = append([]mainPathObject(nil), a.Objects...)
	for i, o := range a.Objects {
		if ddl := cancelledSuccessorDDL(o); ddl != mainPathStatement(o) {
			a.Objects[i].SHA256 = mainPathDigest(strings.TrimSuffix(ddl, ";"))
		}
	}
	return a
}

// UpgradeLiquibaseCancellationGuards runs inside the existing startup
// transaction. Even an already marked database must match the full prior
// catalog and singleton versions before the first replacement.
func UpgradeLiquibaseCancellationGuards(ctx context.Context, tx *sql.Tx) error {
	if err := verifyMainPathCatalog(ctx, tx, false); err != nil {
		return err
	}
	a, err := loadMainPathArtifact(ctx)
	if err != nil {
		return err
	}
	for _, o := range a.Objects {
		ddl := cancelledSuccessorDDL(o)
		if ddl == mainPathStatement(o) {
			continue
		}
		if _, err := tx.ExecContext(ctx, "DROP TRIGGER "+quoteMainPathName(o.Name)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, ddl); err != nil {
			return err
		}
	}
	return VerifyLiquibaseMainPathSchema(ctx, tx)
}
