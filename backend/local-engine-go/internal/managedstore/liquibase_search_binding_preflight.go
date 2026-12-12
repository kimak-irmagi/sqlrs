package managedstore

import (
	"context"
	"database/sql"

	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
)

// rejectUnfinishedLiquibaseSearchBinding validates the current saved search
// format before any migration write or inventory. Read/iteration failures are
// never interpreted as an empty queue. Terminal history and psql are excluded.
// See liquibase-search-path-component-amendment.md В§В§5,7 (SP16/F7вЂ“F10).
func rejectUnfinishedLiquibaseSearchBinding(ctx context.Context, tx *sql.Tx) error {
	var jobs int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE name='prepare_jobs' COLLATE NOCASE`).Scan(&jobs); err != nil {
		return failure(ctx)
	}
	if jobs == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT request_json FROM prepare_jobs WHERE prepare_kind='lb' AND status IN ('queued','running','recovery_required')`)
	if err != nil {
		return failure(ctx)
	}
	defer rows.Close()
	for rows.Next() {
		var request sql.NullString
		if err := rows.Scan(&request); err != nil || !request.Valid {
			return failure(ctx)
		}
		if _, err := searchbinding.DecodeRequest([]byte(request.String)); err != nil {
			return failure(ctx)
		}
	}
	if err := rows.Err(); err != nil {
		return failure(ctx)
	}
	if err := rows.Close(); err != nil {
		return failure(ctx)
	}
	return nil
}
