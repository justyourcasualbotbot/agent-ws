package userapi

import internalapp "github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/app"

// Workspace contract.
type (
	InitRequest        = internalapp.InitRequest
	InitResult         = internalapp.InitResult
	ResolveRequest     = internalapp.ResolveRequest
	ResolveResult      = internalapp.ResolveResult
	ProjectRecord      = internalapp.ProjectRecord
	IdentityInput      = internalapp.IdentityInput
	IdentityResult     = internalapp.IdentityResult
	WorkspaceErrorCode = internalapp.WorkspaceErrorCode
)

// Plan contract.
type (
	ReadPlanRequest      = internalapp.ReadPlanRequest
	ReadPlanResult       = internalapp.ReadPlanResult
	PlanTask             = internalapp.PlanTask
	PlanHeading          = internalapp.PlanHeading
	CheckPlanTaskRequest = internalapp.CheckPlanTaskRequest
	CheckPlanTaskResult  = internalapp.CheckPlanTaskResult
	PlanErrorCode        = internalapp.PlanErrorCode
)

// Sync contract.
type (
	PostStatusRequest = internalapp.PostStatusRequest
	PostStatusResult  = internalapp.PostStatusResult
	ReadEventsRequest = internalapp.ReadEventsRequest
	ReadEventsResult  = internalapp.ReadEventsResult
	SyncRecord        = internalapp.SyncRecord
	SyncErrorCode     = internalapp.SyncErrorCode
)

// System error codes.
const (
	WorkspaceErrNotInitialized = internalapp.WorkspaceErrNotInitialized
	WorkspaceErrSlugNotFound   = internalapp.WorkspaceErrSlugNotFound
	WorkspaceErrLockTimeout    = internalapp.WorkspaceErrLockTimeout
	WorkspaceErrIOFailed       = internalapp.WorkspaceErrIOFailed
	WorkspaceErrPathEscape     = internalapp.WorkspaceErrPathEscape
	PlanErrNotFound            = internalapp.PlanErrNotFound
	PlanErrAnchorNotFound      = internalapp.PlanErrAnchorNotFound
	PlanErrAnchorAmbiguous     = internalapp.PlanErrAnchorAmbiguous
	SyncErrInvalidEnvelope     = internalapp.SyncErrInvalidEnvelope
	SyncErrCursorFailed        = internalapp.SyncErrCursorFailed
)
