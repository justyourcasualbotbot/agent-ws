// Package types holds the workspace system's leaf data types and error codes.
package types

// WorkspaceErrorCode classifies workspace failures.
type WorkspaceErrorCode string

// Workspace error codes.
const (
	WorkspaceErrNotInitialized WorkspaceErrorCode = "NotInitialized"
	WorkspaceErrSlugNotFound   WorkspaceErrorCode = "SlugNotFound"
	WorkspaceErrLockTimeout    WorkspaceErrorCode = "LockTimeout"
	WorkspaceErrIOFailed       WorkspaceErrorCode = "IOFailed"
	WorkspaceErrPathEscape     WorkspaceErrorCode = "PathEscape"
)

// Severity returns the code's bus.ErrorSeverity value. Unknown codes are fatal.
func (c WorkspaceErrorCode) Severity() string {
	switch c {
	case WorkspaceErrNotInitialized, WorkspaceErrSlugNotFound, WorkspaceErrLockTimeout:
		return "recoverable"
	case WorkspaceErrIOFailed:
		return "degraded"
	default:
		return "fatal"
	}
}
