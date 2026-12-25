package types

import "time"

// Command names.
const (
	CmdInitWorkspace    = "InitWorkspace"
	CmdResolveWorkspace = "ResolveWorkspace"
	CmdListProjects     = "ListProjects"
)

// Event names.
const (
	EventWorkspaceInitialized   = "workspace.initialized"
	EventWorkspaceDiskChanged   = "workspace.disk_changed"
	EventWorkspaceHealthChanged = "workspace.health_changed"
	EventConfigRejected         = "config.rejected"
)

// DefaultWSDir is the per-project directory used when none is configured.
const DefaultWSDir = ".agent-ws"

// Phase 1 files inside a project's workspace directory.
const (
	PlanFile     = "plan.md"
	EventsFile   = "events.jsonl"
	FeedbackFile = "feedback.jsonl"
	CursorsFile  = "cursors.json"
)

// RegistryVersion is the current registry.json schema version.
const RegistryVersion = 1

// Agent ID sources, in precedence order.
const (
	AgentSourceFlag    = "flag"
	AgentSourceEnv     = "ws_agent_id"
	AgentSourceThread  = "t3code_thread_id"
	AgentSourceBranch  = "branch"
	AgentSourceDefault = "default"
)

// DefaultAgentID is the last-resort agent identity.
const DefaultAgentID = "main"

// ProjectRecord is one registered project. RootPath and WSDir are absolute.
type ProjectRecord struct {
	Slug      string    `json:"slug"`
	RootPath  string    `json:"root_path"`
	WSDir     string    `json:"ws_dir"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RegistryFile is the schema of registry.json.
type RegistryFile struct {
	Version  int             `json:"version"`
	Projects []ProjectRecord `json:"projects"`
}

// IdentityInput carries the candidates for agent_id resolution. WorktreeDir is
// the directory whose checked-out branch is used; empty skips the branch.
type IdentityInput struct {
	ExplicitFlag string `json:"agent,omitempty"`
	EnvAgentID   string `json:"ws_agent_id,omitempty"`
	ThreadID     string `json:"t3code_thread_id,omitempty"`
	WorktreeDir  string `json:"worktree_dir,omitempty"`
}

// IdentityResult is a resolved agent_id and the level that supplied it.
type IdentityResult struct {
	AgentID string `json:"agent_id"`
	Source  string `json:"source"`
}

// InitRequest registers a project. Path defaults to the process working
// directory. Dir overrides the workspace directory; a relative Dir is confined
// to the project root. Update re-points an already registered project at Dir.
// A non-empty Slug is sanitised to [a-z0-9-] and names the project, also
// renaming a registered one; a slug held by another root gets a -2, -3, … suffix.
type InitRequest struct {
	Path   string `json:"path,omitempty"`
	Dir    string `json:"dir,omitempty"`
	Update bool   `json:"update,omitempty"`
	Slug   string `json:"slug,omitempty"`
}

// InitResult reports what InitWorkspace did.
type InitResult struct {
	Project          ProjectRecord `json:"project"`
	Created          bool          `json:"created"`
	CreatedFiles     []string      `json:"created_files,omitempty"`
	GitignoreWarning bool          `json:"gitignore_warning"`
}

// ResolveRequest finds a project by Slug, or else by the Git root of Path.
// Identity.WorktreeDir defaults to Path; empty environment candidates are read
// from the system's environment.
type ResolveRequest struct {
	Slug     string        `json:"slug,omitempty"`
	Path     string        `json:"path,omitempty"`
	Identity IdentityInput `json:"identity"`
}

// ResolveResult is a resolved project and caller identity.
type ResolveResult struct {
	Project  ProjectRecord  `json:"project"`
	Identity IdentityResult `json:"identity"`
}

// DiskChangedEvent reports debounced changes in a workspace directory.
type DiskChangedEvent struct {
	Slug  string   `json:"slug"`
	WSDir string   `json:"ws_dir"`
	Files []string `json:"files"`
}

// HealthChangedEvent reports a system health transition.
type HealthChangedEvent struct {
	System string `json:"system"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}

// ConfigRejectedEvent reports a refused configuration.
type ConfigRejectedEvent struct {
	System string `json:"system"`
	Reason string `json:"reason"`
}
