package prepare

import "github.com/sqlrs/engine-local/internal/params"

type Request struct {
	PrepareKind       string            `json:"prepare_kind"`
	ImageID           string            `json:"image_id"`
	PsqlArgs          []string          `json:"psql_args"`
	LiquibaseArgs     []string          `json:"liquibase_args,omitempty"`
	LiquibaseExec     string            `json:"liquibase_exec,omitempty"`
	LiquibaseExecMode string            `json:"liquibase_exec_mode,omitempty"`
	LiquibaseEnv      map[string]string `json:"liquibase_env,omitempty"`
	WorkDir           string            `json:"work_dir,omitempty"`
	Stdin             *string           `json:"stdin,omitempty"`
	PlanOnly          bool              `json:"plan_only,omitempty"`
	// Params is the parameter declaration of the recipe (psql only). Values are
	// supplied as psql variables in PsqlArgs. See the parameterized prepare model.
	Params []params.Spec `json:"params,omitempty"`
	// AllowUndeclaredParams permits additional native psql variables as strings
	// when a direct invocation declares types for selected variables.
	AllowUndeclaredParams bool `json:"allow_undeclared_params,omitempty"`
}

type Accepted struct {
	JobID     string `json:"job_id"`
	StatusURL string `json:"status_url"`
	EventsURL string `json:"events_url,omitempty"`
	Status    string `json:"status,omitempty"`
}

type CacheExplainPrepareResult struct {
	Decision        string                  `json:"decision"`
	ReasonCode      string                  `json:"reason_code,omitempty"`
	Signature       string                  `json:"signature,omitempty"`
	MatchedStateID  string                  `json:"matched_state_id,omitempty"`
	ResolvedImageID string                  `json:"resolved_image_id,omitempty"`
	Parameters      []CacheExplainParameter `json:"parameters,omitempty"`
}

// CacheExplainParameter describes one effective binding used in the lookup.
// File parameters report their engine-side path and content hash.
type CacheExplainParameter struct {
	Name   string      `json:"name"`
	Type   params.Type `json:"type"`
	Source string      `json:"source"`
	Value  *string     `json:"value,omitempty"`
	Path   string      `json:"path,omitempty"`
	Hash   string      `json:"hash,omitempty"`
}

type Status struct {
	JobID                 string         `json:"job_id"`
	Status                string         `json:"status"`
	PrepareKind           string         `json:"prepare_kind"`
	ImageID               string         `json:"image_id"`
	PlanOnly              bool           `json:"plan_only,omitempty"`
	PrepareArgsNormalized string         `json:"prepare_args_normalized,omitempty"`
	CreatedAt             *string        `json:"created_at,omitempty"`
	StartedAt             *string        `json:"started_at,omitempty"`
	FinishedAt            *string        `json:"finished_at,omitempty"`
	Tasks                 []PlanTask     `json:"tasks,omitempty"`
	Result                *Result        `json:"result,omitempty"`
	Error                 *ErrorResponse `json:"error,omitempty"`
}

type JobEntry struct {
	JobID                 string  `json:"job_id"`
	Status                string  `json:"status"`
	PrepareKind           string  `json:"prepare_kind"`
	ImageID               string  `json:"image_id"`
	ResolvedImageID       string  `json:"resolved_image_id,omitempty"`
	PrepareArgsNormalized string  `json:"prepare_args_normalized,omitempty"`
	Signature             string  `json:"signature,omitempty"`
	PlanOnly              bool    `json:"plan_only,omitempty"`
	CreatedAt             *string `json:"created_at,omitempty"`
	StartedAt             *string `json:"started_at,omitempty"`
	FinishedAt            *string `json:"finished_at,omitempty"`
}

type Event struct {
	Type    string         `json:"type"`
	Ts      string         `json:"ts"`
	Status  string         `json:"status,omitempty"`
	TaskID  string         `json:"task_id,omitempty"`
	Message string         `json:"message,omitempty"`
	Result  *Result        `json:"result,omitempty"`
	Error   *ErrorResponse `json:"error,omitempty"`
}

type Result struct {
	DSN                   string `json:"dsn"`
	InstanceID            string `json:"instance_id"`
	StateID               string `json:"state_id"`
	ImageID               string `json:"image_id"`
	PrepareKind           string `json:"prepare_kind"`
	PrepareArgsNormalized string `json:"prepare_args_normalized"`
}

type TaskInput struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type PlanTask struct {
	TaskID          string     `json:"task_id"`
	Type            string     `json:"type"`
	PlannerKind     string     `json:"planner_kind,omitempty"`
	Input           *TaskInput `json:"input,omitempty"`
	ImageID         string     `json:"image_id,omitempty"`
	ResolvedImageID string     `json:"resolved_image_id,omitempty"`
	TaskHash        string     `json:"task_hash,omitempty"`
	OutputStateID   string     `json:"output_state_id,omitempty"`
	Cached          *bool      `json:"cached,omitempty"`
	InstanceMode    string     `json:"instance_mode,omitempty"`
	ChangesetID     string     `json:"changeset_id,omitempty"`
	ChangesetAuthor string     `json:"changeset_author,omitempty"`
	ChangesetPath   string     `json:"changeset_path,omitempty"`
}

type TaskEntry struct {
	TaskID          string     `json:"task_id"`
	JobID           string     `json:"job_id"`
	Type            string     `json:"type"`
	Status          string     `json:"status"`
	PlannerKind     string     `json:"planner_kind,omitempty"`
	Input           *TaskInput `json:"input,omitempty"`
	ImageID         string     `json:"image_id,omitempty"`
	ResolvedImageID string     `json:"resolved_image_id,omitempty"`
	ArgsSummary     string     `json:"args_summary,omitempty"`
	TaskHash        string     `json:"task_hash,omitempty"`
	OutputStateID   string     `json:"output_state_id,omitempty"`
	Cached          *bool      `json:"cached,omitempty"`
	InstanceMode    string     `json:"instance_mode,omitempty"`
	ChangesetID     string     `json:"changeset_id,omitempty"`
	ChangesetAuthor string     `json:"changeset_author,omitempty"`
	ChangesetPath   string     `json:"changeset_path,omitempty"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}
