package queue_test

import (
	"database/sql"
	"reflect"
	"testing"
)

// F02/F03: unchanged independent inventory helpers from #174; no constructed
// history or consumer authority is imported. Includes AUTOINCREMENT state.
func issue174ConsumerInventory(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	result := mainPathJournalRows(t, db)
	var sequence string
	handoffCheck(t, db.QueryRow(`SELECT coalesce(group_concat(row,char(10)),'') FROM (SELECT json_array(name,seq) AS row FROM sqlite_sequence ORDER BY name)`).Scan(&sequence))
	result["sqlite_sequence"] = sequence
	return result
}

func issue174ConsumerUnchanged(t *testing.T, db *sql.DB, before map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(issue174ConsumerInventory(t, db), before) {
		t.Fatal("consumer changed complete independent inventory")
	}
}
