package searchbinding

import (
	"encoding/json"
	"errors"
	"testing"
)

// TestSavedSnapshotConsistency isolates the approved SP15–SP18/F7–F10
// interpretation shared by admission, recovery and pre-write store checks.
// Literal vectors deliberately do not use the production encoder as an oracle.
func TestSavedSnapshotConsistency(t *testing.T) {
	const valid = `{"liquibase_args":["update","--changelog-file","master.xml"],"_sqlrs_container_admission":{"search_semantics_revision":1,"search_binding":{"mode":"inherit","roots":[],"resources":[{"operand_kind":"relative_resource","resource_name":"master.xml","path":"master.xml"}]},"normalized_args":["update","--changelog-file","master.xml"],"container_work_dir":"/sqlrs/view/project","mounts":["/sqlrs/view/project"]}}`
	for _, name := range []string{"control", "missing_revision", "null_revision", "unknown_revision", "fraction_revision", "missing_binding", "missing_mode", "unknown_mode", "roots_missing", "none_with_roots", "missing_resources", "traversal", "wrong_resource", "wrong_argv", "wrong_declared_argv"} {
		t.Run(name, func(t *testing.T) {
			var doc map[string]any
			if err := json.Unmarshal([]byte(valid), &doc); err != nil {
				t.Fatal(err)
			}
			s := doc["_sqlrs_container_admission"].(map[string]any)
			b := s["search_binding"].(map[string]any)
			r := b["resources"].([]any)[0].(map[string]any)
			switch name {
			case "missing_revision":
				delete(s, "search_semantics_revision")
			case "null_revision":
				s["search_semantics_revision"] = nil
			case "unknown_revision":
				s["search_semantics_revision"] = 2
			case "fraction_revision":
				s["search_semantics_revision"] = 1.5
			case "missing_binding":
				delete(s, "search_binding")
			case "missing_mode":
				delete(b, "mode")
			case "unknown_mode":
				b["mode"] = "guess"
			case "roots_missing":
				b["mode"] = "explicit_roots"
			case "none_with_roots":
				b["mode"] = "explicit_none"
				b["roots"] = []any{map[string]any{"source": "project", "path": "db"}}
			case "missing_resources":
				delete(b, "resources")
			case "traversal":
				r["path"] = "../master.xml"
			case "wrong_resource":
				r["resource_name"] = "other.xml"
			case "wrong_argv":
				s["normalized_args"] = []string{"update", "--changelog-file", "other.xml"}
			case "wrong_declared_argv":
				doc["liquibase_args"] = []string{"update", "--changelog-file", "other.xml"}
			}
			raw, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			_, err = DecodeRequest(raw)
			if (err == nil) != (name == "control") {
				t.Fatalf("acceptance=%t, err=%v", err == nil, err)
			}
		})
	}
}

// TestExplicitRootConsistency covers the saved-source, containment and argv
// damage cases in SP17/F8–F9, including Windows absolute input coordinates.
func TestExplicitRootConsistency(t *testing.T) {
	const valid = `{"liquibase_args":["update","--changelog-file=C:\\owned\\db\\master.xml","--search-path=db"],"_sqlrs_container_admission":{"search_semantics_revision":1,"search_binding":{"mode":"explicit_roots","roots":[{"source":"project","path":"db"}],"resources":[{"operand_kind":"absolute_coordinate","resource_name":"master.xml","path":"db/master.xml","root_index":0}]},"normalized_args":["update","--changelog-file=master.xml","--search-path=/sqlrs/view/project/db"],"container_work_dir":"/sqlrs/view/project","mounts":["/sqlrs/view/project"]}}`
	for _, name := range []string{"control", "source_missing", "source_unknown", "root_traversal", "root_index_missing", "root_index_negative", "root_index_outside", "outside_root", "wrong_search", "duplicate_search", "duplicate_declared_search", "missing_declared_search_operand", "missing_search_operand", "missing_changelog_operand", "duplicate_changelog", "wrong_coordinate", "unknown_operand", "mount_outside_view", "mount_traversal", "workdir_outside_view", "workdir_unmounted", "empty_args"} {
		t.Run(name, func(t *testing.T) {
			var doc map[string]any
			if err := json.Unmarshal([]byte(valid), &doc); err != nil {
				t.Fatal(err)
			}
			s := doc["_sqlrs_container_admission"].(map[string]any)
			b := s["search_binding"].(map[string]any)
			r := b["resources"].([]any)[0].(map[string]any)
			root := b["roots"].([]any)[0].(map[string]any)
			switch name {
			case "source_missing":
				delete(root, "source")
			case "source_unknown":
				root["source"] = "unadmitted"
			case "root_traversal":
				root["path"] = "../db"
			case "root_index_missing":
				delete(r, "root_index")
			case "root_index_negative":
				r["root_index"] = -1
			case "root_index_outside":
				r["root_index"] = 1
			case "outside_root":
				r["path"] = "outside.xml"
			case "wrong_search":
				s["normalized_args"] = []string{"update", "--changelog-file=master.xml", "--search-path=,"}
			case "duplicate_search":
				s["normalized_args"] = []string{"update", "--changelog-file=master.xml", "--search-path=,", "--searchPath=/sqlrs/view/project/db"}
			case "duplicate_declared_search":
				doc["liquibase_args"] = []string{"update", "--changelog-file=C:\\owned\\db\\master.xml", "--search-path=db", "--searchPath="}
			case "missing_declared_search_operand":
				doc["liquibase_args"] = []string{"update", "--changelog-file=C:\\owned\\db\\master.xml", "--search-path"}
			case "missing_search_operand":
				s["normalized_args"] = []string{"update", "--changelog-file=master.xml", "--search-path"}
			case "missing_changelog_operand":
				s["normalized_args"] = []string{"update", "--changelog-file"}
			case "duplicate_changelog":
				s["normalized_args"] = []string{"update", "--changelog-file=master.xml", "--changelog-file=other.xml"}
			case "wrong_coordinate":
				doc["liquibase_args"] = []string{"update", "--changelog-file=other.xml"}
			case "unknown_operand":
				r["operand_kind"] = "guess"
			case "mount_outside_view":
				s["mounts"] = []string{"/sqlrs/mnt/project"}
			case "mount_traversal":
				s["mounts"] = []string{"/sqlrs/view/../project"}
			case "workdir_outside_view":
				s["container_work_dir"] = "/tmp/project"
			case "workdir_unmounted":
				s["container_work_dir"] = "/sqlrs/view/other"
			case "empty_args":
				s["normalized_args"] = []string{}
			}
			raw, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			_, err = DecodeRequest(raw)
			if (err == nil) != (name == "control") {
				t.Fatalf("acceptance=%t, err=%v", err == nil, err)
			}
		})
	}
}

// TestSnapshotDecodeBoundaries ensures malformed saved values fail generically,
// without returning any of the private request content to callers.
func TestSnapshotDecodeBoundaries(t *testing.T) {
	for _, raw := range []string{`{`, `null`, `{}`, `{"_sqlrs_container_admission":null}`, `{"_sqlrs_container_admission":{"search_semantics_revision":"secret"}}`} {
		if _, err := DecodeRequest([]byte(raw)); !errors.Is(err, ErrInvalid) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	var absent *Snapshot
	if !errors.Is(absent.Validate(nil), ErrInvalid) {
		t.Fatal("nil snapshot accepted")
	}
}
