package libcheck

import (
	wserror "github.com/ws-base-libs/ws-error-go"
)

// ErrorCode classifies structured library-check failures.
type ErrorCode string

const (
	// ErrRemoteUnavailable indicates the live GitHub scan could not be completed.
	ErrRemoteUnavailable ErrorCode = "RemoteUnavailable"
	// ErrInvalidQuery indicates the caller supplied an unusable query or flag.
	ErrInvalidQuery ErrorCode = "InvalidQuery"
)

const (
	severityDegraded    = "degraded"
	severityRecoverable = "recoverable"

	errorSource = "libcheck"
)

// Severity reports how severe a failure with this code is.
func (c ErrorCode) Severity() string {
	if c == ErrRemoteUnavailable {
		return severityDegraded
	}
	return severityRecoverable
}

// CodedError is the code-type-agnostic view of a structured error.
type CodedError = wserror.CodedError

// InvalidQuery builds an InvalidQuery error; cause may be nil.
func InvalidQuery(message string, cause error) error {
	if cause != nil {
		return wserror.Wrap(ErrInvalidQuery, message, errorSource, cause)
	}
	return wserror.New(ErrInvalidQuery, message, errorSource)
}

func remoteUnavailable(message string, cause error) error {
	if cause != nil {
		return wserror.Wrap(ErrRemoteUnavailable, message, errorSource, cause)
	}
	return wserror.New(ErrRemoteUnavailable, message, errorSource)
}
