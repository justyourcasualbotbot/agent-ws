package types

import (
	"encoding/json"
	"time"
)

// Command names.
const (
	CmdPostStatus    = "PostStatus"
	CmdAppendRecord  = "AppendRecord"
	CmdReadEvents    = "ReadEvents"
	CmdReadCursor    = "ReadCursor"
	CmdAdvanceCursor = "AdvanceCursor"
)

// Event names.
const (
	EventStatusUpdated     = "status.updated"
	EventSyncHealthChanged = "sync.health_changed"
)

// Record streams. Each has its own seq.
const (
	StreamEvents   = "events"
	StreamFeedback = "feedback"
)

const (
	// KindStatus is the Kind of records written by PostStatus.
	KindStatus = "status.updated"
	// TargetAll is the default TargetAgent.
	TargetAll = "*"
	// StateInfo is the default StatusPayload.State.
	StateInfo = "info"
)

// Record is one line of events.jsonl or feedback.jsonl.
type Record struct {
	Seq         uint64          `json:"seq"`
	TS          time.Time       `json:"ts"`
	ProjectID   string          `json:"project_id"`
	AgentID     string          `json:"agent_id"`
	ParentAgent string          `json:"parent_agent,omitempty"`
	TaskID      string          `json:"task_id,omitempty"`
	TargetAgent string          `json:"target_agent,omitempty"`
	Kind        string          `json:"kind"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

// StatusPayload is the Payload of a KindStatus record.
type StatusPayload struct {
	Message string `json:"message"`
	State   string `json:"state"`
}

// AgentCursor is one agent's read position in both streams.
type AgentCursor struct {
	FeedbackSeq uint64    `json:"feedback_seq"`
	EventSeq    uint64    `json:"event_seq"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CursorsFile is the schema of cursors.json, keyed by agent_id.
type CursorsFile map[string]AgentCursor

// PostStatusRequest appends a status record to the events stream. WSDir is used
// directly when set; otherwise the project is resolved by Slug or Path.
type PostStatusRequest struct {
	WSDir         string `json:"ws_dir,omitempty"`
	Slug          string `json:"slug,omitempty"`
	Path          string `json:"path,omitempty"`
	ProjectID     string `json:"project_id,omitempty"`
	AgentID       string `json:"agent_id,omitempty"`
	ParentAgent   string `json:"parent_agent,omitempty"`
	TaskID        string `json:"task_id,omitempty"`
	TargetAgent   string `json:"target_agent,omitempty"`
	Message       string `json:"message"`
	State         string `json:"state,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
}

// PostStatusResult is the appended record.
type PostStatusResult struct {
	Record Record `json:"record"`
}

// AppendRecordRequest appends an arbitrary record. Stream defaults to events.
type AppendRecordRequest struct {
	WSDir         string          `json:"ws_dir,omitempty"`
	Stream        string          `json:"stream,omitempty"`
	ProjectID     string          `json:"project_id,omitempty"`
	AgentID       string          `json:"agent_id,omitempty"`
	ParentAgent   string          `json:"parent_agent,omitempty"`
	TaskID        string          `json:"task_id,omitempty"`
	TargetAgent   string          `json:"target_agent,omitempty"`
	Kind          string          `json:"kind"`
	Payload       json.RawMessage `json:"payload,omitempty"`
	CorrelationID string          `json:"correlation_id,omitempty"`
}

// AppendRecordResult is the appended record.
type AppendRecordResult struct {
	Record Record `json:"record"`
}

// ReadEventsRequest reads records with seq above SinceSeq, oldest first. AgentID
// keeps only records written by that agent. Limit <= 0 means no limit.
type ReadEventsRequest struct {
	WSDir    string `json:"ws_dir,omitempty"`
	Slug     string `json:"slug,omitempty"`
	Path     string `json:"path,omitempty"`
	Stream   string `json:"stream,omitempty"`
	SinceSeq uint64 `json:"since_seq,omitempty"`
	AgentID  string `json:"agent_id,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// ReadEventsResult holds the matching records. LatestSeq is the stream's highest
// seq regardless of filters, so it can exceed the last record when Limit applies.
type ReadEventsResult struct {
	Records        []Record `json:"records"`
	LatestSeq      uint64   `json:"latest_seq"`
	SkippedCorrupt int      `json:"skipped_corrupt"`
}

// ReadCursorRequest reads one agent's cursor.
type ReadCursorRequest struct {
	WSDir   string `json:"ws_dir,omitempty"`
	AgentID string `json:"agent_id,omitempty"`
}

// AdvanceCursorRequest raises one agent's cursor. A nil or lower value leaves
// that position unchanged.
type AdvanceCursorRequest struct {
	WSDir       string  `json:"ws_dir,omitempty"`
	AgentID     string  `json:"agent_id,omitempty"`
	EventSeq    *uint64 `json:"event_seq,omitempty"`
	FeedbackSeq *uint64 `json:"feedback_seq,omitempty"`
}
