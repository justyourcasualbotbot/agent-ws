// Package system defines the lifecycle contract every in-process system implements.
package system

import "context"

// SystemErrorCode classifies lifecycle failures.
type SystemErrorCode string

// Lifecycle error codes.
const (
	SystemErrInitFailed   SystemErrorCode = "InitFailed"
	SystemErrStartFailed  SystemErrorCode = "StartFailed"
	SystemErrStopFailed   SystemErrorCode = "StopFailed"
	SystemErrInvalidState SystemErrorCode = "InvalidState"
)

// Health is the coarse health state of a system.
type Health string

// Health states.
const (
	HealthHealthy  Health = "Healthy"
	HealthDegraded Health = "Degraded"
	HealthStopped  Health = "Stopped"
	HealthFailed   Health = "Failed"
)

// HealthStatus is a system's health plus optional detail.
type HealthStatus struct {
	State  Health `json:"state"`
	Detail string `json:"detail,omitempty"`
}

// System is the lifecycle contract. Callers invoke Initialize, Start and Stop
// in that order; Stop is bounded by ctx.
type System interface {
	Initialize(ctx context.Context, configPath string, userOverridesJSON []byte) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
	Version() string
	Health() HealthStatus
}
