package userapi

import (
	"context"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi/internal/libcheck"
)

// Public aliases for the library-check contract.
type (
	// LibCheckRequest describes one library check.
	LibCheckRequest = libcheck.Request
	// LibCheckReport is the deterministic result of a library check.
	LibCheckReport = libcheck.Report
	// LibCheckMatch is one matching repository.
	LibCheckMatch = libcheck.Match
	// LibCheckVerdict is the outcome of a library check.
	LibCheckVerdict = libcheck.Verdict
	// LibCheckErrorCode classifies structured library-check failures.
	LibCheckErrorCode = libcheck.ErrorCode
	// CodedError is the code-type-agnostic view of a structured error.
	CodedError = libcheck.CodedError
	// RepoLister lists the repositories of a GitHub organisation.
	RepoLister = libcheck.RepoLister
	// RemoteRepo is one repository as reported by a RepoLister.
	RemoteRepo = libcheck.RemoteRepo
)

const (
	// LibCheckErrRemoteUnavailable indicates the live GitHub scan failed.
	LibCheckErrRemoteUnavailable = libcheck.ErrRemoteUnavailable
	// LibCheckErrInvalidQuery indicates an unusable query or flag.
	LibCheckErrInvalidQuery = libcheck.ErrInvalidQuery

	// LibCheckBuildNew means nothing existing covers the capability.
	LibCheckBuildNew = libcheck.VerdictBuildNew
	// LibCheckReviewAndExtend means an existing repository matched.
	LibCheckReviewAndExtend = libcheck.VerdictReviewAndExtend
)

// LibCheckDefaultOrgs returns the organisations scanned by default.
func LibCheckDefaultOrgs() []string { return libcheck.DefaultOrgs() }

// LibCheckLanguages returns the accepted language tokens.
func LibCheckLanguages() []string { return libcheck.Languages() }

// LibCheckInvalidQuery builds an InvalidQuery error; cause may be nil.
func LibCheckInvalidQuery(message string, cause error) error {
	return libcheck.InvalidQuery(message, cause)
}

// RunLibCheck performs one library check.
func RunLibCheck(ctx context.Context, req LibCheckRequest) (LibCheckReport, error) {
	return libcheck.Run(ctx, req)
}

// FormatLibCheckText renders a report as terse plain text.
func FormatLibCheckText(report LibCheckReport) string { return libcheck.FormatText(report) }

// FormatLibCheckJSON renders a report as snake_case JSON.
func FormatLibCheckJSON(report LibCheckReport) ([]byte, error) { return libcheck.FormatJSON(report) }
