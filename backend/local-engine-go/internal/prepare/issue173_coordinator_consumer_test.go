// F03/F05 coordinator protocol controls; durable authority remains covered by
// independent guarded SQLite tests. These doubles grant no native proof.
// See docs/architecture/issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

var errIssue173Coordinator = errors.New("coordinator boundary refused")

// Forward to the existing coordinator-only journal except for one failed write.
// A failed write does not mutate the modeled predecessor phase.
type issue173CoordinatorJournal struct {
	*sessionCoordinatorJournal
	fail   string
	writes []string
}

func (j *issue173CoordinatorJournal) hit(name string) error {
	j.writes = append(j.writes, name)
	if j.fail == name {
		return errIssue173Coordinator
	}
	return nil
}
func (j *issue173CoordinatorJournal) AttachLiquibaseSessionRunner(ctx context.Context, s queue.LiquibaseSessionRecord, id string) error {
	if err := j.hit("attach"); err != nil {
		return err
	}
	return j.sessionCoordinatorJournal.AttachLiquibaseSessionRunner(ctx, s, id)
}
func (j *issue173CoordinatorJournal) RequestLiquibaseSessionRunnerStart(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if err := j.hit("start"); err != nil {
		return err
	}
	return j.sessionCoordinatorJournal.RequestLiquibaseSessionRunnerStart(ctx, s)
}
func (j *issue173CoordinatorJournal) MarkLiquibaseSessionRunnerRunning(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if err := j.hit("running"); err != nil {
		return err
	}
	return j.sessionCoordinatorJournal.MarkLiquibaseSessionRunnerRunning(ctx, s)
}

// Only observation or start is refused; all ordinary actions retain the prior
// fixture's intent-before-action checks and exact allocation counters.
type issue173CoordinatorRuntime struct {
	*sessionCoordinatorRuntime
	observe  func(engineRuntime.ContainerInspection, bool, error) (engineRuntime.ContainerInspection, bool, error)
	startErr error
	env      map[string]string
}

func (r *issue173CoordinatorRuntime) InspectNamedContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	v, found, err := r.sessionCoordinatorRuntime.InspectNamedContainer(ctx, name)
	if r.observe != nil {
		return r.observe(v, found, err)
	}
	return v, found, err
}
func (r *issue173CoordinatorRuntime) StartContainer(ctx context.Context, id string) error {
	if r.startErr != nil {
		r.starts++
		return r.startErr
	}
	return r.sessionCoordinatorRuntime.StartContainer(ctx, id)
}
func (r *issue173CoordinatorRuntime) CreateContainer(ctx context.Context, request engineRuntime.RunRequest) (string, error) {
	r.env = request.Env
	return r.sessionCoordinatorRuntime.CreateContainer(ctx, request)
}

// Existing PC04: no covering mount may reach durable create intent. Runner
// launch must preserve caller-owned env while pinning its private helper keys.
func TestIssue173CoordinatorLaunchOwnership(t *testing.T) {
	for _, target := range []string{"/", "/sqlrs", "/sqlrs/capture", "/sqlrs/capture/child", "/sqlrs/capture/../capture"} {
		t.Run(target, func(t *testing.T) {
			c, j, r := sessionCoordinatorFixture()
			before := j.session
			if _, err := c.launchRunner(t.Context(), before, engineRuntime.RunRequest{Mounts: []engineRuntime.Mount{{ContainerPath: target}}}); err == nil {
				t.Fatal("covering mount accepted")
			}
			if !reflect.DeepEqual(j.session, before) || r.creates != 0 || r.starts != 0 {
				t.Fatal("covering mount reached intent or runtime")
			}
		})
	}
	t.Run("caller env remains owned", func(t *testing.T) {
		c, j, base := sessionCoordinatorFixture()
		r := &issue173CoordinatorRuntime{sessionCoordinatorRuntime: base}
		c.runtime = r
		env := map[string]string{"ORDINARY": "retained", "SQLRS_SESSION_ID": "caller value"}
		before := map[string]string{"ORDINARY": "retained", "SQLRS_SESSION_ID": "caller value"}
		session, err := c.launchRunner(t.Context(), j.session, engineRuntime.RunRequest{Env: env})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(env, before) || r.env["ORDINARY"] != "retained" || r.env["SQLRS_SESSION_ID"] != session.SessionID || r.env["SQLRS_HELPER_DIGEST"] != session.CaptureHelperDigest || r.creates != 1 || r.starts != 1 {
			t.Fatal("launch aliased env or lost pinned helper identity", env, r.env)
		}
		r.env["ORDINARY"] = "runtime owned"
		if !reflect.DeepEqual(env, before) {
			t.Fatal("runtime could mutate caller env")
		}
	})
}

// A saved running parent is reusable only with the exact running observation.
// No refused observation permits create/start/exec/remove or phase changes.
func TestIssue173CoordinatorRunningReuse(t *testing.T) {
	for _, mode := range []string{"exact", "foreign", "stopped", "missing", "error"} {
		t.Run(mode, func(t *testing.T) {
			c, j, base := sessionCoordinatorFixture()
			session, err := c.launchRunner(t.Context(), j.session, engineRuntime.RunRequest{})
			if err != nil {
				t.Fatal(err)
			}
			r := &issue173CoordinatorRuntime{sessionCoordinatorRuntime: base}
			c.runtime = r
			r.observe = func(v engineRuntime.ContainerInspection, found bool, err error) (engineRuntime.ContainerInspection, bool, error) {
				switch mode {
				case "foreign":
					v.ID = strings.Repeat("f", 64)
				case "stopped":
					v.Status = "exited"
				case "missing":
					found = false
				case "error":
					err = errIssue173Coordinator
				}
				return v, found, err
			}
			before := j.session
			got, err := c.launchRunner(t.Context(), session, engineRuntime.RunRequest{})
			if mode == "exact" {
				if err != nil || !reflect.DeepEqual(got, session) {
					t.Fatal("exact running parent not reused", err)
				}
			} else if err == nil {
				t.Fatal("unproved saved parent accepted")
			}
			if !reflect.DeepEqual(j.session, before) || r.creates != 1 || r.starts != 1 || r.calls != 0 || r.removes != 0 {
				t.Fatal("running observation changed owner or repeated external action")
			}
		})
	}
}

// A successful start reply alone is insufficient: a contradictory observation
// retains start_requested and does not fabricate the running journal state.
func TestIssue173CoordinatorStartedObservationRefusal(t *testing.T) {
	for _, mode := range []string{"foreign", "created", "missing", "error"} {
		t.Run(mode, func(t *testing.T) {
			c, j, base := sessionCoordinatorFixture()
			r := &issue173CoordinatorRuntime{sessionCoordinatorRuntime: base}
			c.runtime = r
			r.observe = func(v engineRuntime.ContainerInspection, found bool, err error) (engineRuntime.ContainerInspection, bool, error) {
				switch mode {
				case "foreign":
					v.ID = strings.Repeat("f", 64)
				case "created":
					v.Status = "created"
				case "missing":
					found = false
				case "error":
					err = errIssue173Coordinator
				}
				return v, found, err
			}
			if _, err := c.launchRunner(t.Context(), j.session, engineRuntime.RunRequest{}); err == nil {
				t.Fatal("start reply substituted for exact running observation")
			}
			if j.session.RunnerPhase != "start_requested" || j.session.RunnerID != r.id || r.creates != 1 || r.starts != 1 || r.calls != 0 || r.removes != 0 {
				t.Fatal("ambiguous start lost owner or ran downstream work")
			}
		})
	}
}

// Reconciliation uses only attributed predecessor observations. Failed journal
// writes/start/readback must retain the exact remaining owner and prevent every
// later action. This models coordinator order, not a recovery dispatcher.
func TestIssue173CoordinatorReconcileCuts(t *testing.T) {
	for _, mode := range []string{"attach", "start", "start reply", "readback", "running"} {
		t.Run(mode, func(t *testing.T) {
			c, baseJ, baseR := sessionCoordinatorFixture()
			baseJ.session.RunnerPhase = "create_requested"
			baseR.status = "created"
			baseR.labels = map[string]string{"sqlrs.liquibase.session": baseJ.session.SessionID, "sqlrs.liquibase.config": baseJ.session.RunnerConfigDigest, "sqlrs.liquibase.generation": "1", "sqlrs.liquibase.helper": baseJ.session.CaptureHelperDigest}
			j := &issue173CoordinatorJournal{sessionCoordinatorJournal: baseJ}
			r := &issue173CoordinatorRuntime{sessionCoordinatorRuntime: baseR}
			c.journal = j
			c.runtime = r
			switch mode {
			case "attach", "start", "running":
				j.fail = mode
			case "start reply":
				r.startErr = errIssue173Coordinator
			case "readback":
				n := 0
				r.observe = func(v engineRuntime.ContainerInspection, found bool, err error) (engineRuntime.ContainerInspection, bool, error) {
					n++
					if n == 2 {
						v.ID = strings.Repeat("f", 64)
					}
					return v, found, err
				}
			}
			want := j.session
			_, err := c.reconcileRunnerLaunch(t.Context(), want)
			if err == nil {
				t.Fatal("failed reconciliation was accepted")
			}
			if (mode == "attach" || mode == "start" || mode == "running") && !errors.Is(err, errIssue173Coordinator) {
				t.Fatal("journal refusal cause was lost", err)
			}
			phase := "start_requested"
			starts := 1
			writes := []string{"attach", "start"}
			switch mode {
			case "attach":
				phase = "create_requested"
				starts = 0
				writes = []string{"attach"}
			case "start":
				phase = "created"
				starts = 0
			case "running":
				writes = append(writes, "running")
			}
			if j.session.RunnerPhase != phase || r.starts != starts || r.creates != 0 || r.calls != 0 || r.removes != 0 || !reflect.DeepEqual(j.writes, writes) {
				t.Fatal("reconciliation crossed failed boundary", j.session.RunnerPhase, r.starts, j.writes)
			}
			if mode == "attach" {
				if j.session.RunnerID != "" {
					t.Fatal("failed attach bound runtime")
				}
			} else if j.session.RunnerID != r.id {
				t.Fatal("failed reconciliation lost exact runtime locator")
			}
		})
	}
}
