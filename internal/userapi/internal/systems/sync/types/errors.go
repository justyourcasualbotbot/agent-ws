// Package types holds the sync system's leaf data types and error codes.
package types

// SyncErrorCode classifies sync failures.
type SyncErrorCode string

// Sync error codes.
const (
	SyncErrInvalidEnvelope SyncErrorCode = "InvalidEnvelope"
	SyncErrCursorFailed    SyncErrorCode = "CursorFailed"
)

// Severity returns the code's bus.ErrorSeverity value. Unknown codes are fatal.
func (c SyncErrorCode) Severity() string {
	switch c {
	case SyncErrInvalidEnvelope:
		return "recoverable"
	case SyncErrCursorFailed:
		return "degraded"
	default:
		return "fatal"
	}
}
