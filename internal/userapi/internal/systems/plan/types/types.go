package types

// Command names.
const (
	CmdReadPlan      = "ReadPlan"
	CmdCheckPlanTask = "CheckPlanTask"
)

// Event names.
const (
	EventPlanTaskChecked   = "plan.task_checked"
	EventPlanUpdated       = "plan.updated"
	EventPlanHealthChanged = "plan.health_changed"
)

// PlanHeading is one ATX heading. Line is 1-based and informational only.
type PlanHeading struct {
	Level int    `json:"level"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	Line  int    `json:"line"`
}

// PlanTask is one checkable list item. ID is the stable anchor: ExplicitID when
// the line declares one, else Slug. Line is 1-based and never an anchor.
type PlanTask struct {
	ID          string `json:"id"`
	ExplicitID  string `json:"explicit_id,omitempty"`
	Slug        string `json:"slug"`
	Text        string `json:"text"`
	Checked     bool   `json:"checked"`
	Note        string `json:"note,omitempty"`
	SectionSlug string `json:"section_slug,omitempty"`
	Line        int    `json:"line"`
}

// ReadPlanRequest reads plan.md. WSDir is used directly when set; otherwise the
// project is resolved by Slug or Path. Section selects one heading subtree.
type ReadPlanRequest struct {
	WSDir   string `json:"ws_dir,omitempty"`
	Slug    string `json:"slug,omitempty"`
	Path    string `json:"path,omitempty"`
	Section string `json:"section,omitempty"`
}

// ReadPlanResult is the whole plan or one section. Section is the matched
// heading's slug, empty for the whole document.
type ReadPlanResult struct {
	Markdown string        `json:"markdown"`
	Section  string        `json:"section,omitempty"`
	Headings []PlanHeading `json:"headings"`
	Tasks    []PlanTask    `json:"tasks"`
}

// CheckPlanTaskRequest sets a task's checkbox to Checked. A non-empty Note
// replaces the task's inline note.
type CheckPlanTaskRequest struct {
	WSDir         string `json:"ws_dir,omitempty"`
	Slug          string `json:"slug,omitempty"`
	Path          string `json:"path,omitempty"`
	ID            string `json:"id"`
	Checked       bool   `json:"checked"`
	Note          string `json:"note,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
	AgentID       string `json:"agent_id,omitempty"`
}

// CheckPlanTaskResult is the task after the request. Changed is false when
// plan.md already matched it. Markdown is the whole document.
type CheckPlanTaskResult struct {
	Task     PlanTask `json:"task"`
	Changed  bool     `json:"changed"`
	Markdown string   `json:"markdown"`
}

// PlanTaskCheckedEvent reports a task changed by CheckPlanTask.
type PlanTaskCheckedEvent struct {
	ProjectID string `json:"project_id"`
	AgentID   string `json:"agent_id"`
	TaskID    string `json:"task_id"`
	Checked   bool   `json:"checked"`
	Note      string `json:"note,omitempty"`
	Line      int    `json:"line"`
}

// PlanUpdatedEvent reports that plan.md changed.
type PlanUpdatedEvent struct {
	ProjectID    string `json:"project_id"`
	WSDir        string `json:"ws_dir"`
	TaskCount    int    `json:"task_count"`
	CheckedCount int    `json:"checked_count"`
}
