package prepare

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

// OA06/OA07: real local operations through the service's immutable capability.
// Connected metadata fixtures preserve their real SQLite/StateFS ownership;
// they do not substitute for native Docker qualification.
// See issue173-coverage-boundary-amendment-2026-12-08.md.
type oaConnectedOps struct {
	fileops.Native
	fail           string
	writes, closes int
	hits           int
	atCut          func()
}

func (o *oaConnectedOps) cut(label string) error {
	if label == o.fail {
		o.hits++
		if o.atCut != nil {
			o.atCut()
		}
		return errOA
	}
	return nil
}
func (o *oaConnectedOps) WriteFile(p string, b []byte, m fs.FileMode) error {
	label := ""
	if filepath.Base(p) == "liquibase.properties" {
		o.writes++
		if o.writes == 1 {
			label = "planning-config-write"
		} else if o.writes == 2 {
			label = "session-config-write"
		}
	}
	if filepath.Base(p) == stateBuildMarkerName {
		label = "state-marker-write"
	}
	if e := o.cut(label); e != nil {
		return e
	}
	return o.Native.WriteFile(p, b, m)
}
func (o *oaConnectedOps) Remove(p string) error {
	label := ""
	switch filepath.Base(p) {
	case "liquibase.properties":
		o.closes++
		if o.closes == 1 {
			label = "planning-config-close"
		} else if o.closes == 2 {
			label = "session-config-close"
		}
	case "capture.sh":
		label = "planning-helper-remove"
	case "step-capture.sh":
		label = "session-helper-remove"
	}
	if e := o.cut(label); e != nil {
		return e
	}
	return o.Native.Remove(p)
}
func TestOA06And07ConnectedArtifactRefusal(t *testing.T) {
	for _, cut := range []string{"control", "planning-config-write", "planning-config-close", "session-config-write", "session-config-close", "planning-helper-remove", "session-helper-remove", "state-marker-write"} {
		t.Run(cut, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			if m.projectionOwner != nil {
				t.Fatal("fixture selected IO before test owner could supply it")
			}
			ops := &oaConnectedOps{fail: cut}
			m.ownedIO = ownedArtifactIO{ops: ops}
			sqlAtCut, startsAtCut, passwordsAtCut, instancesAtCut, statesAtCut := -1, -1, -1, -1, -1
			ops.atCut = func() {
				sqlAtCut, startsAtCut, passwordsAtCut = r.invocations, r.starts, r.passwords
				if e := db.QueryRow("SELECT count(*) FROM instances").Scan(&instancesAtCut); e != nil {
					t.Fatal(e)
				}
				if e := db.QueryRow("SELECT count(*) FROM states").Scan(&statesAtCut); e != nil {
					t.Fatal(e)
				}
			}
			outcome := runIssue174Workflow(t, m, p, job)
			if cut == "control" {
				if outcome != preparecost.Succeeded || ops.writes != 2 || ops.closes != 2 {
					t.Fatal("complete native IO control", outcome, ops.writes, ops.closes)
				}
				return
			}
			status, found := m.Get(job)
			if !found || outcome == preparecost.Succeeded || status.Status == StatusSucceeded || ops.hits != 1 {
				t.Fatal("IO refusal hid failure or missed boundary", outcome, status.Status, ops.hits)
			}
			if r.invocations != sqlAtCut || r.starts != startsAtCut || r.passwords != passwordsAtCut {
				t.Fatal("IO refusal allowed more SQL, replacement DB or credential activation", r.invocations, sqlAtCut, r.starts, startsAtCut)
			}
			var instances, states int
			if e := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); e != nil {
				t.Fatal(e)
			}
			if e := db.QueryRow("SELECT count(*) FROM states").Scan(&states); e != nil {
				t.Fatal(e)
			}
			if instances != instancesAtCut || states != statesAtCut {
				t.Fatal("IO refusal allowed later publication", instances, instancesAtCut, states, statesAtCut)
			}
			if status.Status == StatusFailed {
				if len(r.containers) != 0 || len(r.databases) != 0 || instances != 0 {
					t.Fatal("terminal failure retained owned physical resources")
				}
			} else if status.Status != "recovery_required" {
				t.Fatal("unsafe failure classification", status.Status)
			}
			if strings.Contains(strings.ToLower(fmtOAStatus(status.Error)), "password=") {
				t.Fatal("public error exposed protected settings")
			}
		})
	}
}
func fmtOAStatus(v any) string { return fmt.Sprint(v) }
