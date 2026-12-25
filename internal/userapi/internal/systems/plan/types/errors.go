// Package types holds the plan system's leaf data types and error codes.
package types

// PlanErrorCode classifies plan failures.
type PlanErrorCode string

// Plan error codes.
const (
	PlanErrNotFound        PlanErrorCode = "PlanNotFound"
	PlanErrAnchorNotFound  PlanErrorCode = "PlanAnchorNotFound"
	PlanErrAnchorAmbiguous PlanErrorCode = "PlanAnchorAmbiguous"
)

// Severity returns the code's bus.ErrorSeverity value. Unknown codes are fatal.
func (c PlanErrorCode) Severity() string {
	switch c {
	case PlanErrNotFound, PlanErrAnchorNotFound, PlanErrAnchorAmbiguous:
		return "recoverable"
	default:
		return "fatal"
	}
}
