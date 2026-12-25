# go_tech_spec.md — Language Specification (Go)

This document specifies how a project built on this family of specs is realized in **Go** — targeting active Go-supported release lines (the latest two supported minor releases), pinned per project via `go` and `toolchain` directives in `go.mod`, with `CGO_ENABLED=0` as the pure-Go build default: language standards and version pinning, toolchain, naming, package and `internal/` encapsulation mechanics, concurrency and cancellation (`context.Context`), structured error-value form, interface signatures, code generation, test and race-detection defaults, `go.mod`/`go.sum` and `deps.json` dependency-manifest mechanics, and concrete build and layout mechanics. It is a **language spec (`1b`)** of the layered set and is read **alongside** `base_tech_spec.md` and whichever architecture spec(s) the project matches (e.g. `system_architecture_spec.md`) — never instead of them.

This document is **language-bound on purpose and domain-free**. It fixes Go mechanics — the active-release version policy, the `cmd/` / public surface / nested `internal/` encapsulation model (compiler-enforced isolation from `cmd/`, paired with `golangci-lint` `depguard` for sibling-system boundary enforcement), idiomatic `(T, error)` returns backed by a structured, typed error value, and pure-Go static-first build targets — and never a product or a domain. For dependency resolution, `go.mod` + `go.sum` is the sole authoritative manifest for all Go dependencies (third-party modules and `ws-*-go` base libraries alike, cached under `$WS_ROOT/ws-cache/go/mod` via `GOMODCACHE`), while root `deps.json` handles non-Go/unmanaged dependencies and multi-language `native_manifests` indexing.

It applies to every project written in Go — CLIs, local daemons, background services, and networked backends alike. Projects with no Go code do not include this document in their spec set. Sections §2–§6, §10–§12, and §14 apply to every Go project (with clauses specific to `system_architecture_spec.md` explicitly marked where they appear); sections §7–§9, §13, and §15 apply only when the project includes `system_architecture_spec.md`.

Per-project answers flow in one direction: the universal mechanics are fixed here, and the toolchain decision points this spec defers (§14) are answered once at planning time and recorded in `project_understanding.md`. Nothing downstream re-opens them.

One boundary sentence closes the set: `base_tech_spec.md` states the shared rules, matched architecture specs shape the system, and this spec states how Go realizes them.

## 0. Document Map — How This Spec Joins the Set

Realizes `base_tech_spec.md` §1. This file is the language layer (`1b`) for Go:

| # | Document | Path | Scope | Created |
|---|---|---|---|---|
| 1a | `base_tech_spec.md` | `docs/base_tech_spec.md` | Language-agnostic shared ideas — process, principles, contracts, planning | Once, reused; mandated in every set |
| 1b | `go_tech_spec.md` (this doc) | `docs/go_tech_spec.md` | Go realization of the base — standards, toolchain, naming, package encapsulation, concurrency, errors, build mechanics | Once, reused; in the set for every Go project |
| 1c | architecture specs + companions (e.g. `system_architecture_spec.md`, `web_ui_tech_spec.md`) | `docs/…` | Architecture layers, contracts, deployment, workflow | Once, reused |

**What this spec does NOT create.** No new per-project doc, no new log, no parallel plan. Its only per-project trace is the toolchain answers it defers, recorded in `project_understanding.md` (§14).

---

## 1. Scope & Boundaries

| Owned here | Realization |
|---|---|
| Language & standards | Active Go-supported release lines, `go.mod` `go` + `toolchain` pinning, `CGO_ENABLED=0` pure-Go build default, `context.Context` concurrency/cancellation, no `init()` side effects (§2) |
| Toolchain | `go`, `gofmt`/`goimports`, `go vet`, `golangci-lint`, `go test -race` (`CGO_ENABLED=1`), `$WS_ROOT/ws-cache/go/mod`, canonical `scripts/` (§3, §14) |
| Naming | Module paths, short lowercase packages, idiomatic Go exported names (no `I` interface prefix), `<Domain>ErrorCode`, `*_gen.go` banners — split into universal and conditional tables (§4) |
| Package encapsulation | Universal Go compiler-enforced `internal/` hiding and `go.mod` consumption (§5.3–§5.4); `cmd/` / `userapi` / `userapi/internal/systems/` split + `golangci-lint` `depguard` sibling-system enforcement *(conditional — `system_architecture_spec.md`, §5.1–§5.2)* |
| Error-value form | Idiomatic `(T, error)` returns backed by a structured, typed error value (`Error()`, `Unwrap()`, `CodedError`, `errors.Is`/`As`), strict `panic` boundary (§6) |
| Interface signatures *(conditional)* | `System`, `App`, `HealthStatus` — the exact Go surfaces when paired with `system_architecture_spec.md` (§7, §8) |
| Code generation *(conditional)* | `user_types_gen.go` type aliases via `go generate`, build-step wiring when paired with `system_architecture_spec.md` (§8) |
| Wire types *(conditional)* | JSON-serializable Stage-3+ wire payloads, `snake_case` tags, RFC 3339 UTC `time.Time` timestamps, `ErrorDetail` with `Severity`, and envelope types when paired with `system_architecture_spec.md` (§9) |
| Manifest mechanics | `go.mod` + `go.sum` as sole authoritative Go manifest; root `deps.json` (`native_manifests`) for non-Go deps and multi-language indexing (§10) |
| Base-lib mechanics | Stdlib-first rule, standalone out-of-tree `ws-<name>-go` workshop → tagged GitHub module → `go.mod` consumption, fake subpackages (§11) |
| Concrete layout | The Go entries of the project tree (§12) |

Lessons taught by building real Go projects land in `## Amendments` in failure-mode-first form (`base_tech_spec.md` §14).

---

## 2. Language & Standards

Applies to every Go project (and realizes `system_architecture_spec.md` §3 when paired with it).

**Active release policy & version pinning.** Projects target **active Go-supported release lines** (the latest two supported minor releases). Every `go.mod` pins both `go` and `toolchain` explicitly (D3) so local builds, containers, and CI compile against the same toolchain version without silent drift.

**Pure-Go static-first build default.** Production binaries build with `CGO_ENABLED=0` by default (D4), producing self-contained static binaries with predictable cross-compilation. CGO is enabled explicitly (`CGO_ENABLED=1`) when running `go test -race` (§3, D4/D5) or when a project records a justified CGO dependency in `project_understanding.md` (D4).

**Language & concurrency discipline:**
- **`context.Context` first, never stored:** pass `ctx context.Context` as the first parameter on every I/O, lifecycle, and long-running boundary; never store a `context.Context` inside a struct.
- **Structured goroutine ownership:** every goroutine has an explicit owner, observes a bounded exit signal (`ctx.Done()`), and is joined (`sync.WaitGroup` or `errgroup.Group`) before shutdown completes *(when paired with `system_architecture_spec.md`, before `Stop(ctx)` returns)*.
- **Immutability across boundaries:** pass small payloads by value; never share mutable slices or maps across goroutines without cloning or transferring sole ownership.
- **Idiomatic small interfaces:** define narrow interfaces where they are consumed; never use an `I` prefix (`System`, `App`, `Bus`, not `ISystem`).
- **No `init()` side effects:** never register handlers, open files, connect sockets, or mutate package-level state in `init()`. All wiring happens explicitly at startup *(when paired with `system_architecture_spec.md`, inside `internal/app` startup wiring, §8.2)*.
- **Typed boundaries over `any`:** avoid untyped `any` / `map[string]any` across package boundaries *(and across the `userapi` contract boundary when paired with `system_architecture_spec.md`)*; use concrete structs or constrained generics.
- **Explicit error checks:** never discard an error with `_`; wrap or return it with context (§6).
- **`//go:embed` discipline:** embed only immutable build-time assets (schemas, templates, static bundles); never embed mutable runtime configuration.
- **Strict `panic` boundary:** reserve `panic` for unrecoverable programmer bugs; recover at goroutine, dispatcher, and transport boundaries (§6).

---

## 3. Toolchain & Automation

Realizes `base_tech_spec.md` §3 & §13 (and `system_architecture_spec.md` §3.1 when paired with it):

| Role | Tool | Fixed here |
|---|---|---|
| Build, modules, codegen | `go` | Pinned `go` + `toolchain` in `go.mod`; `scripts/build.sh` explicitly sets `CGO_ENABLED=0` for pure-Go production binaries; CI builds with `-mod=readonly` |
| Formatting | `gofmt` / `goimports` | `gofmt -l .` exits `0` even when files are unformatted — Gate 1 (`scripts/lint.sh`) must check `test -z "$(gofmt -l .)"` (or `golangci-lint fmt --diff`); `scripts/format.sh` applies formatting locally |
| Static analysis & boundaries | `go vet` + `golangci-lint` | Pinned `golangci-lint` + committed `.golangci.yml` enforcing lints and `depguard` package boundaries (§5, §8.6) |
| Testing & race detection | `go test -race` | `scripts/test.sh` explicitly sets `CGO_ENABLED=1` for `go test -race -timeout 60s ./...` so an exported `CGO_ENABLED=0` in a developer shell or CI environment never breaks race testing (`base_tech_spec.md` §13) |
| Shared module cache | `GOMODCACHE` | Rooted under `$WS_ROOT/ws-cache/go/mod` (`base_tech_spec.md` §3, §8) |

**Host vs. containerized toolchain (D3).** Host-native Go is the default for fast inner-loop `go test -race` and static builds. Projects requiring full build containerization check `$WS_ROOT/ws-workspaces/` and `gh repo list ws-workspaces` during planning before authoring any new workspace container (`base_tech_spec.md` §8).

**Canonical task scripts (D2):**
- Standalone Go projects use `scripts/{generate,build,test,lint,format,dev}.sh`.
- In multi-language repositories (e.g. a Go backend paired with a TypeScript browser UI), Go keeps the primary script names (`scripts/{generate,build,test,lint,format,dev}.sh`) — or scopes to `scripts/*_go.sh` when paired with another backend language — while browser UI scripts use `scripts/*_ui.sh`.
- Every script is invoked verbatim by humans, agents, README, and CI; no surface invents ad-hoc `go build` or `go test` flag sets.

---

## 4. Naming & Conventions

Realizes `base_tech_spec.md` §8 and `system_architecture_spec.md` §14.3, §16.7 in idiomatic Go.

**Universal Go naming (every Go project):**

| Artefact | Convention | Example |
|---|---|---|
| App Go module path | `github.com/<owner>/<project>` | `github.com/owner/agent-tools` |
| Base lib module path (repo) | `github.com/ws-base-libs/ws-<name>-go` (`v2+` adds `/v2`) | `github.com/ws-base-libs/ws-error-go` |
| Go package name | short lowercase single word, no `_` or `-` | `wserror`, `cli`, `store`, `types` |
| Exported type / interface | `PascalCase` — **no `I` prefix** | `Error`, `CodedError`, `Store`, `Client` |
| Unexported helper / field | `camelCase` | `parseConfig`, `userOverridesJSON` |
| Acronyms in identifiers | Consistent Go case (`ID`, `HTTP`, `JSON`, `URL`, `UTC`) | `CorrelationID`, `HTTPAddr`, `JSONSchema` |
| Error code type / constants | `<Domain>ErrorCode` / `<Domain>Err<Name>` | `StoreErrNotFound StoreErrorCode = "NotFound"` |
| Source / test / generated files | `snake_case.go` / `<name>_test.go` / `*_gen.go` (with `// Code generated ... DO NOT EDIT.`) | `client.go`, `client_test.go`, `schema_gen.go` |

**Conditional naming *(applies when paired with `system_architecture_spec.md`)*:**

| Artefact | Convention | Example |
|---|---|---|
| Public contract package | `<module>/pkg/userapi` (or `<module>/internal/userapi`, D7) | `github.com/owner/app/pkg/userapi` |
| Hidden app implementation | `<userapi>/internal/app` | `github.com/owner/app/pkg/userapi/internal/app` |
| Base system contract | `<userapi>/internal/system` | `github.com/owner/app/pkg/userapi/internal/system` |
| System behavior package | `<userapi>/internal/systems/<name>` | `github.com/owner/app/pkg/userapi/internal/systems/model` |
| System shared-types package | `<userapi>/internal/systems/<name>/types` | `github.com/owner/app/pkg/userapi/internal/systems/model/types` |
| System private implementation | `<userapi>/internal/systems/<name>/internal/...` | `github.com/owner/app/pkg/userapi/internal/systems/model/internal/pool` |
| Generated user types file | `<userapi>/user_types_gen.go` | `pkg/userapi/user_types_gen.go` |
| System lifecycle error codes | `SystemErrorCode` / `SystemErr<Name>` | `SystemErrInitFailed SystemErrorCode = "InitFailed"` |

---

## 5. Package & `internal/` Encapsulation Mechanics

Go's compiler-enforced `internal/` hiding (§5.3) and external `ws-*-go` module consumption via `go.mod` (§5.4) are **universal** and apply to every Go project. The two-surface `cmd/` → `userapi` → `userapi/internal/{app,system,systems}` layout and import matrix (§5.1–§5.2) apply when paired with `system_architecture_spec.md`, realizing `system_architecture_spec.md` §4 using Go's `internal/` compiler rule plus `golangci-lint` (`depguard`).

### 5.1 The two authored surfaces — public surface + nested `internal/` *(applies when paired with `system_architecture_spec.md`)*

```text
cmd/
└── <app>/
    └── main.go                     ★ User-written entry point — imports ONLY the public surface
pkg/                                (or internal/ for closed binary-only apps; D7)
└── userapi/                        ★ PUBLIC CONTRACT — the only authored surface cmd/ may import
    ├── app.go                      — App interface, AppStatus, AppErrorCode, CodedError, Error, New(...)
    ├── user_types_gen.go           — generated exported type aliases for cmd/ (§8.5)
    └── internal/                   ★ NESTED internal/ — COMPILER-UNREACHABLE from cmd/!
        ├── app/                    — hidden App wiring + bus orchestration (§8.2)
        ├── system/                 — base System contract & HealthStatus (§7)
        └── systems/                — system packages
            ├── model/              — behavioral package (only internal/app may import)
            │   ├── model_system.go — implements system.System
            │   ├── types/          — shared domain types & error codes (sibling systems may import)
            │   └── internal/       — system-private details (COMPILER-UNREACHABLE from siblings!)
            └── cache/
                ├── cache_system.go
                ├── types/
                └── internal/
```

Nesting `internal/` **under `userapi/`** (rather than at the repository root) makes Go's compiler enforce the contract physically: only packages rooted at `userapi/` can import `userapi/internal/...`; `cmd/<app>/main.go` cannot import `internal/app`, `internal/system`, or any `internal/systems/...` package at compile time.

### 5.2 Import rules *(applies when paired with `system_architecture_spec.md`)*

| Code location | Public surface (`userapi`) | `userapi/internal/app` | `userapi/internal/systems/<other>` (behavior) | `userapi/internal/systems/<other>/types` (data) | `userapi/internal/systems/<other>/internal` | External & `ws-*-go` modules (`go.mod`) |
|---|---|---|---|---|---|---|
| `cmd/<app>/main.go` | **YES** *(incl. re-exported `CodedError` / `Error[Code]`)* | **NO** *(compiler)* | **NO** *(compiler)* | **NO** *(compiler; use `userapi` aliases)* | **NO** *(compiler)* | CLI/flag/signal stdlib & CLI helper only *(structured error types arrive via `userapi` aliases — never import `ws-error-go` directly)* |
| `userapi/*.go` | self | **YES** *(wires `New` & aliases contract types)* | **NO** *(`depguard`)* | **YES** *(in `user_types_gen.go` only, user-facing `types` packages only)* | **NO** *(compiler)* | stdlib + shared error module (`ws-error-go`) only |
| `userapi/internal/app` | **NO** *(cycle-free)* | self | **YES** *(startup wiring only)* | **YES** | **NO** *(compiler)* | **YES** |
| `userapi/internal/systems/<name>` | **NO** *(compiler — import cycle)* | **NO** *(`depguard`)* | **NO** *(`depguard`)* | **YES** *(data only)* | **NO** *(compiler)* | **YES** |
| `userapi/internal/systems/<name>/types` | **NO** | **NO** | **NO** | **NO** *(keep leaf packages acyclic)* | **NO** | shared error module (`ws-error-go`) + stdlib only *(if aliasing another base lib's error codes, package is internal-only, §6 & §8.5)* |
| Standalone base-lib workshop repo (`ws-<name>-go/`, §11) | **NO** | **NO** | **NO** | **NO** | **NO** | own `go.mod` only |

### 5.3 Universal `internal/` hiding (every Go project)

Every Go module — whether a full multi-system service, a small CLI, or a standalone `ws-<name>-go` base library — places non-public helpers, protocol details, and implementation types under an `internal/` subtree so the Go compiler rejects external imports by construction (`base_tech_spec.md` §6). Exported packages expose only the smallest surface callers need; never rely on naming conventions or documentation comments to hide internal packages.

### 5.4 External and `ws-*-go` module consumption via `go.mod` (every Go project)

Both third-party Go modules and promoted `ws-*-go` base libraries are declared solely in `go.mod` + `go.sum` and resolved from `GOMODCACHE=$WS_ROOT/ws-cache/go/mod` (§10). To any importing Go package, a `ws-*-go` base library is structurally indistinguishable from a third-party module: a pinned module path, an exported package surface, and its own compiler-isolated `internal/` tree. Workshop clones outside `<project-root>/` are never imported or wired via committed `replace` directives (§11).

---

## 6. Error Values in Go

Realizes `base_tech_spec.md` §4 (errors are values) (and `system_architecture_spec.md` §2.7, §11 when paired with it).

**Idiomatic `(T, error)` returns & typed-nil discipline.** Fallible operations always return `error` — `(T, error)` or `error` — never a concrete `*Error[Code]` return type and never a typed `nil` pointer (which compares non-nil when boxed in `error`). Absence is expressed with `(T, bool)` or a `nil` pointer, never an error.

**Structured, typed error value & non-generic inspection.** Expected failures return `*Error[Code]` carrying `Code`, `Message`, `Source`, and — as a deliberate Go extension to `base_tech_spec.md` §4's three-field error value so `errors.Is`/`errors.As` unwrapping works idiomatically — an optional `Cause error`, implementing the non-generic `CodedError` interface:

```go
// Provided by github.com/ws-base-libs/ws-error-go (package wserror)
type CodedError interface {
	error
	ErrorCode() string
	ErrorMessage() string
	ErrorSource() string
}

type Error[Code ~string] struct {
	Code    Code
	Message string
	Source  string
	Cause   error
}

func (e *Error[Code]) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s [%s]: %s: %v", e.Source, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s [%s]: %s", e.Source, e.Code, e.Message)
}

func (e *Error[Code]) Unwrap() error        { return e.Cause }
func (e *Error[Code]) ErrorCode() string    { return string(e.Code) }
func (e *Error[Code]) ErrorMessage() string { return e.Message }
func (e *Error[Code]) ErrorSource() string  { return e.Source }
```

When paired with `system_architecture_spec.md`, `pkg/userapi/app.go` re-exports `CodedError` and `Error[Code]` as Go type aliases (§8.1), so `cmd/<app>/main.go` can inspect typed errors with `errors.As` without importing `ws-error-go` directly (§5.2).

**Code sets & include-isolation rule.** Each domain or system defines its `<Name>ErrorCode` string type and constants in one place *(when paired with `system_architecture_spec.md`, in `systems/<name>/types/errors.go`)*. Any system `types` package that aliases error codes from another base library beyond the shared error module (`ws-error-go`) — for example, a config system's `types` package aliasing a config library's error enum — stays **internal-only** and must **never** be re-exported in `pkg/userapi/user_types_gen.go` (§8.5, mirroring `system_architecture_spec.md` §6.3 and §7.6). Startup configuration failures reach `cmd/` through `userapi.AppErrConfigNotFound` / `userapi.AppErrConfigInvalid`.

**`panic` / `recover` discipline.** `panic` is strictly reserved for programmer bugs and invariant violations and must never cross system or package boundaries. Bus dispatchers, worker goroutines, and HTTP handlers recover panics at the boundary, log the stack trace, and *(when paired with `system_architecture_spec.md`)* emit a fatal failure event and transition health to `HealthFailed`.

---

## 7. System Contract in Go

*(Applies when paired with `system_architecture_spec.md`.)* Realizes `base_tech_spec.md` §6, §7, §13 and `system_architecture_spec.md` §6:

```go
// pkg/userapi/internal/system/system.go
package system

import "context"

type SystemErrorCode string

const (
	SystemErrInitFailed   SystemErrorCode = "InitFailed"
	SystemErrStartFailed  SystemErrorCode = "StartFailed"
	SystemErrStopFailed   SystemErrorCode = "StopFailed"
	SystemErrInvalidState SystemErrorCode = "InvalidState"
)

type Health string

const (
	HealthHealthy  Health = "Healthy"
	HealthDegraded Health = "Degraded"
	HealthStopped  Health = "Stopped"
	HealthFailed   Health = "Failed"
)

type HealthStatus struct {
	State  Health `json:"state"`
	Detail string `json:"detail,omitempty"`
}

type System interface {
	Initialize(ctx context.Context, configPath string, userOverridesJSON []byte) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
	Version() string
	// Health is used by unit tests, startup/shutdown diagnostics, or by the system itself
	// when publishing health events onto the bus; internal/app aggregates App.Status()
	// from observed bus health events and never polls System.Health() directly after startup (§8.2).
	Health() HealthStatus
}
```

**Behavioral rules for every `System` implementation:**
- **Lifecycle order:** `Initialize` → `Start` → `Stop`, called synchronously by `internal/app` (§8.2). Invalid transitions return `*wserror.Error[system.SystemErrorCode]` with `SystemErrInvalidState`.
- **Config ownership & fail-loud validation:** inside `Initialize`, the system loads its Tier 1 config file (`configPath`), decodes with strict unknown-field checking (`json.NewDecoder(...).DisallowUnknownFields()`), applies defaults (Tier 0), and merges only whitelisted `user_override` fields from `userOverridesJSON` (Tier 2). Any unknown or non-whitelisted field fails loudly with `SystemErrInitFailed` (detail in `Message` and `Source`) and emits `config.rejected`.
- **Bus-only inter-system communication:** systems never hold references to sibling systems; they subscribe to commands/events during `Initialize` and publish events through the injected bus.
- **Bounded shutdown:** `Stop(ctx)` signals worker goroutines to exit, waits for them to join up to `ctx.Done()`, and returns `SystemErrStopFailed` if drain exceeds the deadline.
- **Standalone unit tests:** every system runs standalone `go test -race` against an in-process bus with `context.WithTimeout` and `t.Cleanup` — never requiring a second real system (`base_tech_spec.md` §13).

---

## 8. App Layer in Go

*(Applies when paired with `system_architecture_spec.md`.)* Realizes `base_tech_spec.md` §6 and `system_architecture_spec.md` §7.

### 8.1 `pkg/userapi/app.go` — the public contract

The only authored surface `cmd/<app>/main.go` may import. Re-exports `CodedError` and `Error[Code ~string]` alongside `AppErrorCode`, `AppStatus`, `App`, and `New()`, so `cmd/<app>/main.go` can inspect typed errors with `errors.As` without importing `ws-error-go` or any `internal/` package:

```go
// pkg/userapi/app.go — the public contract (or internal/userapi/app.go for binary-only apps, D7)
package userapi

import (
	"context"

	internalapp "github.com/owner/app/pkg/userapi/internal/app"
	wserror "github.com/ws-base-libs/ws-error-go"
)

type CodedError = wserror.CodedError
type Error[Code ~string] = wserror.Error[Code]

type AppErrorCode = internalapp.ErrorCode

const (
	AppErrConfigNotFound   = internalapp.ErrConfigNotFound
	AppErrConfigInvalid    = internalapp.ErrConfigInvalid
	AppErrSystemInitFailed = internalapp.ErrSystemInitFailed
	AppErrAlreadyRunning   = internalapp.ErrAlreadyRunning
	AppErrNotRunning       = internalapp.ErrNotRunning
)

type AppStatus = internalapp.Status

type App interface {
	Start(ctx context.Context, configPath string) error
	Stop(ctx context.Context) error
	Status() AppStatus
}

func New() App { return internalapp.New() }
```

### 8.2 `pkg/userapi/internal/app/app.go` — the hidden implementation

Lives beneath `pkg/userapi/internal/` so it is compiler-unreachable from `cmd/`, and never imports `pkg/userapi` (avoiding import cycles):

- **Startup (`Start`):** parses `config/app.config.json`, constructs the bus and every declared system, initializes `ConfigSystem` first to extract each system's opaque `userOverridesJSON` section, calls `Initialize(ctx, cfgPath, overrides)` synchronously on each system (aborting startup with `ErrConfigNotFound`, `ErrConfigInvalid`, or `ErrSystemInitFailed` on failure), calls `Start(ctx)` on each system, and sends initial commands through the bus.
- **Runtime orchestration & `Status()`:** after `Start` returns, `internal/app` orchestrates **only via the bus** — it never calls system behavior methods directly. In particular, `internal/app` aggregates `App.Status()` from health events observed on the bus (protected by a mutex or atomic snapshot) rather than polling `System.Health()` directly after startup (`system_architecture_spec.md` §7.2).
- **Shutdown (`Stop`):** lets the message loop drain, then calls `Stop(ctx)` directly on each system in **reverse initialization order** (the `system_architecture_spec.md` §2.2/§5.7 lifecycle exception — there is no `Stop` bus command).

### 8.3 `cmd/<app>/main.go` — the user-written entry point

Stays minimal: parses CLI flags, installs `signal.NotifyContext`, drives `userapi.New()`, and maps structured errors to exit codes via `userapi.Error[userapi.AppErrorCode]` / `userapi.CodedError`:

```go
// cmd/<app>/main.go
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/owner/app/pkg/userapi"
)

func main() {
	cfgPath := flag.String("config", "config/app.config.json", "path to app config")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := userapi.New()
	if err := app.Start(ctx, *cfgPath); err != nil {
		var appErr *userapi.Error[userapi.AppErrorCode]
		if errors.As(err, &appErr) {
			fmt.Fprintf(os.Stderr, "startup failed [%s]: %s\n", appErr.Code, appErr.Message)
		} else {
			fmt.Fprintf(os.Stderr, "startup failed: %v\n", err)
		}
		os.Exit(1)
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Stop(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "shutdown failed: %v\n", err)
		os.Exit(1)
	}
}
```

### 8.4 Why this split

| Artifact | Owned by | Imports | Purpose |
|---|---|---|---|
| `pkg/userapi/app.go` | Public contract | stdlib, `ws-error-go`, `userapi/internal/app` | Declares the stable user-facing API and error aliases (`CodedError`, `Error[Code]`, `AppErrorCode`). |
| `pkg/userapi/user_types_gen.go` | Build (`go generate`) | user-facing `userapi/internal/systems/<name>/types` only | Re-exports user-facing system domain types as Go type aliases without exposing `internal/` to `cmd/`. |
| `pkg/userapi/internal/app/` | Internal wiring | `userapi/internal/system`, `systems/*`, external & `ws-*-go` modules | Wires systems at startup, orchestrates via bus, aggregates `Status()` from bus events. |
| `cmd/<app>/main.go` | Entry point | `pkg/userapi` + stdlib/CLI helpers only | Thin process wrapper; adding a system never requires editing `main.go`. |

### 8.5 Generating `user_types_gen.go`

`tools/gen_user_types.go` (invoked by `scripts/generate.sh` via `//go:generate`) inspects an explicit allowlist of user-facing `systems/<name>/types` packages and emits exported Go type aliases (`type ModelHandle = modeltypes.ModelHandle`) and `const` re-exports into `pkg/userapi/user_types_gen.go` with a standard `// Code generated by tools/gen_user_types.go; DO NOT EDIT.` header.

**Strict isolation rules (generator fails loudly on violation):**
- Every generated import path must end in `/types` under `userapi/internal/systems/` — never `internal/app`, never a system behavior package, and never another system's `internal/`.
- Any system `types` package that aliases error codes from another base library beyond `ws-error-go` (such as a config system aliasing a config library's error enum) stays **internal-only** and must **never** be listed for re-export in `pkg/userapi/user_types_gen.go` (§6; `system_architecture_spec.md` §6.3, §7.6). Startup configuration failures reach `cmd/` through `userapi.AppErrConfigNotFound` / `userapi.AppErrConfigInvalid`.
- `scripts/lint.sh` verifies generated output is fresh (zero diff after `scripts/generate.sh`) so nothing builds against stale aliases (`base_tech_spec.md` §6).

**Fallback (no codegen, D7):** A small project may hand-maintain `pkg/userapi/types.go` with explicit Go type aliases instead of running `tools/gen_user_types.go`. Unlike C++23 or TypeScript, Go's manual alias file preserves **100% compiler-enforced `internal/` isolation from `cmd/`** (because `userapi/internal/` remains unreachable from `cmd/` at compile time) and is therefore **not** a deviation from `base_tech_spec.md` §6.

### 8.6 Enforcement

Enforced physically by construction: the **Go compiler** blocks `cmd/` from importing anything under `userapi/internal/` and blocks every system from importing any sibling's `internal/`, while **`golangci-lint` (`depguard`)** enforces intra-module boundaries between `userapi`, `internal/app`, and sibling systems.

Because `depguard` matches package path **prefixes** rather than `*` globs, `user-types-gen-isolation` uses `list-mode: strict` on `**/userapi/user_types_gen.go` with explicit `allow:` entries for each exported user-facing `.../internal/systems/<name>/types` package (automatically denying `.../internal/app` and every unlisted behavior package), reinforced by an explicit `deny:` on `.../internal/app` and a generator-time assertion in `tools/gen_user_types.go` that every emitted import path ends in `/types`:

```yaml
# .golangci.yml (excerpt — normative golangci-lint v2 depguard boundary rules)
version: "2"
linters:
  enable:
    - depguard
    - errcheck
    - errorlint
    - govet
    - staticcheck
  settings:
    depguard:
      rules:
        userapi-isolation:
          list-mode: lax
          files:
            - "**/userapi/*.go"
            - "!**/userapi/user_types_gen.go"
          deny:
            - pkg: "github.com/owner/app/pkg/userapi/internal/systems"
              desc: "userapi/*.go must not import system packages directly"
        user-types-gen-isolation:
          # depguard matches package path prefixes (not '*' globs):
          # list-mode: strict blocks every unlisted import (including internal/app
          # and all system behavior packages); list each user-facing .../types package explicitly.
          list-mode: strict
          files:
            - "**/userapi/user_types_gen.go"
          allow:
            - "github.com/owner/app/pkg/userapi/internal/systems/model/types"
            - "github.com/owner/app/pkg/userapi/internal/systems/cache/types"
          deny:
            - pkg: "github.com/owner/app/pkg/userapi/internal/app"
              desc: "user_types_gen.go must never import internal/app"
            - pkg: "github.com/owner/app/pkg/userapi/internal/system"
              desc: "user_types_gen.go must never import internal/system"
        system-isolation:
          # Note: importing pkg/userapi from a system is already rejected by the Go compiler
          # as an import cycle (userapi -> internal/app -> internal/systems/*).
          # Do not deny prefix "github.com/owner/app/pkg/userapi" here, as depguard prefix
          # matching would also block internal/system and sibling .../types packages.
          list-mode: lax
          files:
            - "**/internal/systems/**"
            - "!**/internal/systems/**/types/**"
          deny:
            - pkg: "github.com/owner/app/pkg/userapi/internal/app"
              desc: "systems must not import internal/app"
        system-types-leaf:
          list-mode: lax
          files:
            - "**/internal/systems/**/types/**"
          deny:
            - pkg: "github.com/owner/app/pkg/userapi/internal"
              desc: "system types packages are leaf data packages"
```

*(Note: when adding a new sibling system, add a matching per-system `depguard` rule or CI package-graph check asserting that `systems/<A>` never imports `systems/<B>` outside `systems/<B>/types`, and add any newly user-facing `systems/<name>/types` package to `user-types-gen-isolation`'s explicit `allow:` list.)*

---

## 9. Wire Types & Serialization in Go

*(Applies when paired with `system_architecture_spec.md`.)* Realizes `base_tech_spec.md` §5 and `system_architecture_spec.md` §5.8 (plus `web_ui_tech_spec.md` §6.2 when paired with a browser UI):

- **Target Stage 1–2 (in-process):** rich Go values are allowed (respecting §2 immutability).
- **Target Stage 3+ (IPC / network / browser):** every event and command payload sent or received by that system must be strictly JSON-serializable:
  - **Wire JSON field casing default:** **`snake_case`** (`json:"correlation_id"`, `json:"expects_response"`, `json:"request_id"`, `json:"completed_at"`, `json:"created_at"`), matching `system_architecture_spec.md` §5.3–§5.4 and `web_ui_tech_spec.md` §5.2–§5.3. Go struct fields remain idiomatic `PascalCase` with explicit `json:"snake_case"` tags; the project's API projection/schema is the project-level tiebreaker.
  - **Wire timestamps default:** **ISO-8601 / RFC 3339 UTC strings** (`time.Time`, always constructed with `.UTC()`, marshaling as RFC 3339 UTC such as `"2026-09-10T12:00:00Z"`). The API projection/schema is the project-level tiebreaker if a project chooses epoch milliseconds.
  - **Forbidden field types:** no `chan`, `func`, `complex64`/`complex128`, unexported state required for meaning, or raw `error` interface fields.
  - **Wire `ErrorDetail` with `Severity` (`system_architecture_spec.md` §11.2–§11.3):** error payloads carry a serializable `ErrorDetail` struct with explicit `Severity`:

```go
type ErrorSeverity string

const (
	SeverityRecoverable ErrorSeverity = "recoverable"
	SeverityDegraded    ErrorSeverity = "degraded"
	SeverityFatal       ErrorSeverity = "fatal"
)

type ErrorDetail struct {
	Code     string        `json:"code"`
	Severity ErrorSeverity `json:"severity"`
	Message  string        `json:"message,omitempty"`
	Source   string        `json:"source,omitempty"`
}
```

- **Universal envelope headers** (`Type`, `Source`, `Timestamp`, `CorrelationID` — plus `Target` and `ExpectsResponse` for commands) are always serializable regardless of stage.
- **Message-type registry:** lowercase dot-case past-tense constants for events (`"model.loaded"`, `"index.built"`, `"record.stored"`); imperative `PascalCase` constants for commands (`"LoadModel"`, `"BuildIndex"`).

**Event envelope (Go):**

| Field | Go Type | JSON Tag | Notes |
|---|---|---|---|
| `Type` | `MessageType` | `json:"type"` | Past-tense dot-case constant |
| `Source` | `string` | `json:"source"` | Emitting system name |
| `Timestamp` | `time.Time` | `json:"timestamp"` | RFC 3339 UTC string (always `.UTC()`) |
| `Payload` | typed struct / `json.RawMessage` | `json:"payload"` | Event-specific data |
| `CorrelationID` | `string` | `json:"correlation_id,omitempty"` | Matches originating command |

**Command envelope (Go):**

| Field | Go Type | JSON Tag | Notes |
|---|---|---|---|
| `Type` | `MessageType` | `json:"type"` | Imperative `PascalCase` constant |
| `Source` | `string` | `json:"source"` | Calling system or app name |
| `Target` | `string` | `json:"target,omitempty"` | Named handler when addressed |
| `Timestamp` | `time.Time` | `json:"timestamp"` | RFC 3339 UTC string (always `.UTC()`) |
| `Payload` | typed struct / `json.RawMessage` | `json:"payload"` | Command-specific data |
| `CorrelationID` | `string` | `json:"correlation_id"` | Response correlation handle |
| `ExpectsResponse` | `bool` | `json:"expects_response"` | Emits correlated response event |

**Good** — Stage-3+ wire payload with `snake_case` JSON tags, RFC 3339 UTC `time.Time`, and serializable `*ErrorDetail`:

```go
type QueryCompleted struct {
	RequestID   string       `json:"request_id"`
	ResultCount int          `json:"result_count"`
	CompletedAt time.Time    `json:"completed_at"`
	Error       *ErrorDetail `json:"error,omitempty"`
}
```

**Bad** — non-serializable Go types and raw `error` on a Stage-3+ payload:

```go
type QueryCompleted struct {
	RequestID string
	DoneCh    chan struct{} // fails JSON marshaling; meaningless across processes
	Err       error         // interface — drops code, severity, and source on the wire
}
```

---

## 10. Dependency Manifest — `go.mod`, `go.sum`, and `deps.json`

Realizes `base_tech_spec.md` §3, §8 (one-authoritative-manifest-per-dependency) and §10:

- **`go.mod` + `go.sum` is the sole authoritative manifest for all Go dependencies** — third-party Go modules and promoted `ws-*-go` base libraries alike. Never duplicate a Go module pin in `deps.json`.
- **Root `deps.json`** is used only in multi-language projects (where its top-level `native_manifests` map references `"go": "go.mod"` or `"api": "api/go.mod"` without duplicating pins) or in projects with non-Go/unmanaged assets hydrated into `$WS_ROOT/ws-libs/` by `$WS_ROOT/ws-tools/sync`.
- **Shared module cache:** `GOMODCACHE=$WS_ROOT/ws-cache/go/mod` (`base_tech_spec.md` §3, §8). Dependencies are never vendored or copied into `<project-root>/`.
- **Pin & hygiene discipline:** CI builds with `-mod=readonly`; committed local `replace` directives are forbidden; `go.work` and `go.work.sum` are gitignored; `GOPRIVATE=github.com/ws-base-libs/*` is configured when private base libs are used (D11). Pin updates land only through deliberate manifest commits (`base_tech_spec.md` §10).

---

## 11. Base Libraries in Go

Realizes `base_tech_spec.md` §3 & §8.

- **Stdlib-first rule:** prefer Go's standard library (`net/http`, `log/slog`, `context`, `encoding/json`, `errors`, `sync`, `testing`) before creating a base library or adding a third-party dependency.
- **Pre-creation live GitHub org & `$WS_ROOT` inventory (two mandatory checkpoints):**
  1. **Once during project planning** (before `project_understanding.md` or `project_plan.md` schedules any base-lib, workspace, or sandbox creation): scan both local `$WS_ROOT/{ws-libs,ws-cache,ws-workspaces,ws-sandboxes}` and the live GitHub organisations (`gh repo list ws-base-libs`, `gh repo list ws-workspaces`, and `gh repo list ws-sandboxes` when a sandbox is considered), matching by **capability and language** across `-go`-suffixed and legacy un-suffixed repos. Record the reuse / extend / create inventory in `docs/spec_selection.md` and ratify it in `docs/project_understanding.md`.
  2. **Before creating any base library mid-project:** re-run the `$WS_ROOT` + live GitHub org scan, audit any existing sibling or legacy repo, present the reuse / extend / create recommendation, and obtain **explicit lead sign-off** before creating a standalone workshop repo.
  - **Legacy un-suffixed repo warning:** legacy un-suffixed repositories in `ws-base-libs` (such as `ws-error`, `ws-eventbus`, and `ws-config`) are **C++23** repositories, not Go modules — never mistake them for Go libraries or attempt to `go get` them.
- **Standalone out-of-tree workshop → promote at first use → `go.mod` consumption:**
  - Create and test every new Go base library in a standalone workshop directory **outside `<project-root>/`** (`ws-<name>-go/` with its own `go.mod`, exported package, `internal/` helpers, `*_test.go`, and `README.md`). There is no consumption path from the workshop into the project build; never commit local `replace` directives.
  - At first use, promote via the version-control sub-agent to `github.com/ws-base-libs/ws-<name>-go`, tag (`v0.1.0`; breaking major releases use the Go module path suffix `/v2`, `/v3`, …), and require the tagged version in `go.mod` + `go.sum`.
  - To modify an existing base lib: clone into a standalone working copy outside `<project-root>/`, branch, run standalone `CGO_ENABLED=1 go test -race ./...`, and open an upstream PR (preferred) or record a pinned branch/pseudo-version in `project_understanding.md`'s branch-ref register.
- **Phase-gate lifecycle reviews:** run at every phase gate and before release (`base_tech_spec.md` §8) — verify tag hygiene, branch-ref register, continued justification, and absence of orphaned workshop clones.
- **Library families (`ws-<family>-<member>-go`):** publish deterministic in-memory test doubles under a `fake` subpackage (e.g. `ws-bus-go/fake`) so downstream systems run fast, deterministic unit tests without external infrastructure.

---

## 12. Project Layout in Go

Realizes `base_tech_spec.md` §3 and `system_architecture_spec.md` §16.3. Entries tagged *(system_architecture_spec.md)* apply when paired with `system_architecture_spec.md`. Matched companion language or architecture specs add their own `docs/` entries and top-level directories (e.g. a browser UI companion adds its docs under `docs/` and its frontend root under `ui/`).

```text
<project-root>/
├── docs/
│   ├── spec_selection.md            # spec-assembly record + planning reuse/extend/create inventory
│   ├── base_tech_spec.md            # 1a — shared rules
│   ├── go_tech_spec.md              # 1b — this document
│   ├── system_architecture_spec.md  # 1c — matched architecture spec (when in scope)
│   ├── project_understanding.md     # 2 — idea, contracts, accepted stack, error catalog
│   ├── testing_spec.md              # 3 — test strategy, CI gates
│   ├── git_workflow.md              # 4 — git/GitHub conventions
│   ├── project_plan.md              # 5 — phased plan with self-contained briefs
│   ├── agent_workflow.md            # 6 — optional agent operating rules
│   └── worklog.md                   # 7 — append-only task execution log
├── cmd/
│   └── <app>/
│       └── main.go                  # user-written entry point (§8.3)
├── pkg/userapi/                     # ★ public contract (or internal/userapi/, D7) (system_architecture_spec.md)
│   ├── app.go
│   ├── user_types_gen.go
│   └── internal/                    # ★ compiler-isolated internals (app/, system/, systems/)
├── tests/                           # cross-package integration & golden CLI tests
├── tools/                           # Go code generators (e.g. gen_user_types.go — system_architecture_spec.md)
├── scripts/                         # canonical commands (generate, build, test, lint, format, dev)
├── config/                          # runtime config, three tiers (§7) (system_architecture_spec.md)
├── schemas/                         # JSON / OpenAPI / Protobuf schemas (§9)
├── tmp/                             # gitignored ephemeral state (handoff/, scratchpad/)
├── build/                           # gitignored compiled binaries
├── go.mod                           # sole authoritative Go manifest (§10)
├── go.sum                           # checksum lockfile (§10)
├── .golangci.yml                    # linter + depguard boundary config (§8.6)
├── deps.json                        # multi-language projects or projects with non-Go/unmanaged assets only (§10)
└── README.md
```

Standalone base-lib workshop repos (`ws-<name>-go/`) live outside `<project-root>/`. **Absolute paths are forbidden in specs, plans, and briefs.**

---

## 13. Worked Example — Stage 2.1 `ws-error-go`

*(Applies when paired with `system_architecture_spec.md`. Assumes the mandatory planning-time `ws-base-libs`, `ws-workspaces`, and `$WS_ROOT` inventory recorded in `docs/spec_selection.md` confirmed that legacy `ws-error` is a C++23 repository and no Go error module exists to reuse or extend. Per `base_tech_spec.md` §9, executor briefs below carry zero `§` pointers — every required rule is inlined.)*

**Stage brief 2.1 — `ws-error-go` base library**

| Field | Value |
|---|---|
| Stage ID | 2.1 |
| Goal | Create, verify, and promote the domain-free Go structured error-value base library (`github.com/ws-base-libs/ws-error-go`), then verify consumption from the app repository. |
| Delivers | Standalone workshop repository `ws-error-go` (outside `<project-root>/`: `go.mod`, `error.go`, `error_test.go`, `README.md`), promoted to `github.com/ws-base-libs/ws-error-go` tagged `v0.1.0`, required in root `go.mod` + `go.sum`, and verified by a consumer unit test in the app repository. |
| Depends on | Stage 1.2 (scaffold closed) and confirmed planning-time `gh repo list ws-base-libs` check. |
| Stage context | Module path `github.com/ws-base-libs/ws-error-go`, package `wserror`; standard library only; active Go release pinned via `go` and `toolchain` in `go.mod`. Exports `CodedError` (`error`, `ErrorCode() string`, `ErrorMessage() string`, `ErrorSource() string`), `Error[Code ~string]` (`Code`, `Message`, `Source`, `Cause error`, implementing `Error() string`, `Unwrap() error`, and `CodedError`), and generic constructors `New[Code ~string](code Code, message, source string) error` and `Wrap[Code ~string](code Code, message, source string, cause error) error` returning `error` (never a typed `nil`). Developed and tested standalone outside `<project-root>/` — never placed inside `<project-root>/` and never wired via a committed `replace` directive. Gate-1 formatting uses `test -z "$(gofmt -l .)"` (because `gofmt -l` exits `0` on unformatted files); race testing runs with `CGO_ENABLED=1 go test -race -timeout 60s ./...`. |
| Stage gate | 1. Standalone `test -z "$(gofmt -l .)"`, `go vet ./...`, `golangci-lint run`, and `CGO_ENABLED=1 go test -race -timeout 60s ./...` pass in `ws-error-go`. 2. `v0.1.0` tagged on `github.com/ws-base-libs/ws-error-go` and required in root `go.mod` + `go.sum` (`-mod=readonly` clean). 3. App consumer test passes verifying `errors.As` (both `*wserror.Error[Code]` and `wserror.CodedError`) and `errors.Is`. 4. User runs `./scripts/lint.sh && ./scripts/test.sh` and confirms green. |

**Task 2.1.1 — Implement `wserror.Error[Code]`, `CodedError`, and constructors**

| Field | Value |
|---|---|
| Task ID | 2.1.1 |
| Goal | Implement generic `Error[Code ~string]`, `CodedError`, `New[Code ~string]`, `Wrap[Code ~string]`, `Error()`, and `Unwrap()` with standalone tests and docs in the workshop repo. |
| Context | Module `github.com/ws-base-libs/ws-error-go`, package `wserror`, stdlib only. `Error()` handles a `nil` receiver cleanly (`"<nil>"`), formats `Source`, `Code`, `Message`, and optional `Cause`. Constructors `New[Code ~string](code Code, message, source string) error` and `Wrap[Code ~string](code Code, message, source string, cause error) error` always return the `error` interface (never a concrete `*Error[Code]` or typed `nil`). |
| Inputs | Stage 1.2 closed; standalone `ws-error-go/` workshop directory created outside `<project-root>/`. |
| Outputs | `ws-error-go/go.mod`, `ws-error-go/error.go`, `ws-error-go/error_test.go`, `ws-error-go/README.md` (all inside the standalone workshop repo outside `<project-root>/`). |
| Files touched | `ws-error-go/go.mod`, `ws-error-go/error.go`, `ws-error-go/error_test.go`, `ws-error-go/README.md` (create). |
| Steps | 1. Initialize standalone `go.mod` with the active Go minor pin (`go` + `toolchain`) and `module github.com/ws-base-libs/ws-error-go`. 2. Implement `CodedError`, `Error[Code ~string]`, `New[Code ~string](code Code, message, source string) error`, `Wrap[Code ~string](code Code, message, source string, cause error) error`, `Error()`, `Unwrap()`, and `CodedError` accessors in `error.go`. 3. Write table-driven tests in `error_test.go` covering formatting with and without `Cause`, `nil`-receiver formatting, `Unwrap`, `errors.Is`, `errors.As` against both `*Error[Code]` and `CodedError`, distinct `Code` types not colliding, and non-typed-nil returns. 4. Document purpose, usage, and API in `README.md`. 5. Run `test -z "$(gofmt -l .)"`, `go vet ./...`, and `CGO_ENABLED=1 go test -race -timeout 60s ./...` inside `ws-error-go/`. |
| Tests | `error_test.go` passes under `CGO_ENABLED=1 go test -race -timeout 60s ./...`; `test -z "$(gofmt -l .)"` and `go vet ./...` exit `0`. |
| Depends on | 1.2.1 |
| Handoff note | Task 2.1.2 promotes the workshop repo to `ws-base-libs/ws-error-go` at tag `v0.1.0`. Write execution handoff state to `tmp/handoff/2.1.1.md` inside the **app repository's** `tmp/handoff/` (never inside the standalone workshop repo). |

**Task 2.1.2 — Promote `ws-error-go` (`v0.1.0`) and add `go.mod` dependency**

| Field | Value |
|---|---|
| Task ID | 2.1.2 |
| Goal | Publish `ws-error-go` to `github.com/ws-base-libs/ws-error-go` tagged `v0.1.0` and pin it in the app repository's `go.mod` and `go.sum`. |
| Context | Version-control operations (`git push`, tag `v0.1.0`, repo creation in `ws-base-libs`) are executed by the version-control sub-agent; code-writing tasks never run `git`/`gh`. After promotion, the app repository consumes `github.com/ws-base-libs/ws-error-go@v0.1.0` purely through `go.mod` + `go.sum` with `GOMODCACHE=$WS_ROOT/ws-cache/go/mod` and zero `replace` directives. |
| Inputs | Task 2.1.1 (`tmp/handoff/2.1.1.md`); verified standalone `ws-error-go/` workshop repo. |
| Outputs | `go.mod`, `go.sum` (app repository). |
| Files touched | `go.mod`, `go.sum` (modify). |
| Steps | 1. Hand off `ws-error-go/` to the version-control sub-agent to create/push `github.com/ws-base-libs/ws-error-go` and tag `v0.1.0`. 2. In the app repository, run `go get github.com/ws-base-libs/ws-error-go@v0.1.0` and `go mod tidy` with `GOMODCACHE=$WS_ROOT/ws-cache/go/mod`. 3. Confirm `go.mod` has no `replace` directive and `go list -mod=readonly -m github.com/ws-base-libs/ws-error-go` prints `v0.1.0`. |
| Tests | `go list -mod=readonly -m github.com/ws-base-libs/ws-error-go` returns `v0.1.0`; `./scripts/build.sh` exits `0`. |
| Depends on | 2.1.1 |
| Handoff note | Task 2.1.3 adds a consumer test in `tests/wserror_consumer_test.go` verifying module consumption from the app repository. Write handoff state to `tmp/handoff/2.1.2.md`. |

**Task 2.1.3 — Consumer verification test in app repository**

| Field | Value |
|---|---|
| Task ID | 2.1.3 |
| Goal | Add a consumer test in the app repository verifying `ws-error-go` works identically to a third-party module. |
| Context | Import `wserror "github.com/ws-base-libs/ws-error-go"`. Define a local test error-code type `type sampleErrorCode string` and verify `wserror.New`, `wserror.Wrap`, `errors.Is`, and `errors.As` for both `*wserror.Error[sampleErrorCode]` and `wserror.CodedError`. |
| Inputs | Task 2.1.2 (`tmp/handoff/2.1.2.md`); root `go.mod` pinning `v0.1.0`. |
| Outputs | `tests/wserror_consumer_test.go`. |
| Files touched | `tests/wserror_consumer_test.go` (create). |
| Steps | 1. Create `tests/wserror_consumer_test.go` exercising `wserror.New`, `wserror.Wrap`, `errors.Is`, and `errors.As` (concrete `*wserror.Error[sampleErrorCode]` and `wserror.CodedError`). 2. Run `./scripts/lint.sh` and `./scripts/test.sh`. |
| Tests | `./scripts/lint.sh` and `./scripts/test.sh` (`CGO_ENABLED=1 go test -race -timeout 60s ./...`) exit `0`. |
| Depends on | 2.1.2 |
| Handoff note | Stage 2.1 ready for stage-gate verification and user-test sign-off. Write handoff state to `tmp/handoff/2.1.3.md`. |

---

## 14. Planning-Time Question Catalog

Every Go project resolves these decision points once at planning time and records the answers in `project_understanding.md` (or `testing_spec.md` where noted).

| ID | Question | Recommended default | Recorded in |
|---|---|---|---|
| D1 | Go module path & binary layout | `github.com/<owner>/<project>`, one dir per binary under `cmd/<bin>/` | `project_understanding.md` — toolchain answers |
| D2 | Task automation scripts | Standalone Go: `scripts/{generate,build,test,lint,format,dev}.sh`; multi-language repos: Go keeps primary names (or `scripts/*_go.sh` when paired with another backend) while browser UI uses `scripts/*_ui.sh` | `project_understanding.md` — toolchain answers |
| D3 | Go version pin & toolchain host | Latest active Go release (`go` + `toolchain` in `go.mod`); host-native Go default (scan `$WS_ROOT/ws-workspaces/` and `gh repo list ws-workspaces` if containerizing) | `project_understanding.md` — toolchain answers |
| D4 | Pure-Go build default & targets | `CGO_ENABLED=0` set in `scripts/build.sh` for production binaries; `CGO_ENABLED=1` explicitly set in `scripts/test.sh` for `go test -race` | `project_understanding.md` — toolchain answers |
| D5 | Test & race-detection policy | `CGO_ENABLED=1 go test -race -timeout 60s ./...` (explicit `CGO_ENABLED=1` overrides any shell `CGO_ENABLED=0`) | `testing_spec.md` (seeded from `project_understanding.md`) |
| D6 | Quality & boundary linting | Pinned `golangci-lint` with `depguard` (§8.6) + Gate-1 `test -z "$(gofmt -l .)"` (or `golangci-lint fmt --diff`) | `project_understanding.md` — toolchain answers |
| D7 | Public contract root & `user_types_gen.go` *(conditional — `system_architecture_spec.md`)* | `pkg/userapi/` (or `internal/userapi/` for closed binary-only apps); generated `user_types_gen.go` default (manual `types.go` preserves 100% compiler isolation and is not a deviation) | `project_understanding.md` — toolchain answers |
| D8 | Wire-type codegen | Pinned generator when machine-readable schemas exist; else hand-written `json:"snake_case"` structs + golden contract tests | `project_understanding.md` — toolchain answers |
| D9 | Structured logging | Stdlib `log/slog` | `project_understanding.md` — toolchain answers |
| D10 | CLI & HTTP router libraries | Stdlib `net/http` `ServeMux`; stdlib `flag` or one pinned CLI lib (`cobra`/`kong`) | `project_understanding.md` — toolchain answers |
| D11 | Shared cache & private modules | `GOMODCACHE=$WS_ROOT/ws-cache/go/mod`; `GOPRIVATE=github.com/ws-base-libs/*` when private | `project_understanding.md` — toolchain answers |
| D12 | README command surface | Full canonical script set used verbatim across README, briefs, and CI | `project_understanding.md` — toolchain answers |

---

## 15. Good vs Bad — Go Reference

*(Applies when paired with `system_architecture_spec.md`; subsections §15.6–§15.7 also serve as universal Go reference examples for wire JSON and dependency hygiene.)*

### 15.1 Package & Boundary Encapsulation

**Good** — sibling system imports only data types (`.../types`), never behavior or `internal/`:

```go
package cache

import (
	modeltypes "github.com/owner/app/pkg/userapi/internal/systems/model/types"
)

func (s *System) keyFor(h modeltypes.ModelHandle) string {
	return string(h.ID)
}
```

**Bad** — sibling system imports another system's behavior package or reaches into private helpers:

```go
package cache

import (
	"github.com/owner/app/pkg/userapi/internal/systems/model"               // forbidden (depguard)
	"github.com/owner/app/pkg/userapi/internal/systems/model/internal/pool" // forbidden (Go compiler)
)
```

### 15.2 Concurrency, Cancellation & Handler Offloading

**Good** — command handler offloads slow work onto a `WaitGroup`-tracked, context-bound goroutine with `recover()`, RFC 3339 UTC `Timestamp`, and `ErrorDetail` carrying `Severity`:

```go
func (s *System) handleBuild(ctx context.Context, cmd bus.Command) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in build worker", "panic", r, "stack", string(debug.Stack()))
				s.markFailed("build worker panicked")
			}
		}()

		res, err := s.runBuild(ctx, cmd.Payload)
		if err != nil {
			s.bus.Publish(bus.Event{
				Type:          types.EventIndexBuildFailed,
				Source:        s.Name(),
				Timestamp:     time.Now().UTC(),
				CorrelationID: cmd.CorrelationID,
				Payload: types.IndexBuildFailed{
					Error: toErrorDetail(err, types.SeverityRecoverable),
				},
			})
			return
		}
		s.bus.Publish(bus.Event{
			Type:          types.EventIndexBuilt,
			Source:        s.Name(),
			Timestamp:     time.Now().UTC(),
			CorrelationID: cmd.CorrelationID,
			Payload:       res,
		})
	}()
}
```

**Bad** — blocking the system's single inbound worker or spawning untracked goroutines with no panic boundary:

```go
func (s *System) handleBuild(cmd bus.Command) {
	// Untracked goroutine: leaks on Stop(ctx), no context cancellation, no recover()
	go func() {
		_ = s.runBuild(context.Background(), cmd.Payload)
	}()
}
```

### 15.3 Bus Communication & Event/Command Naming

**Good** — past-tense dot-case events emitted on the bus; no direct calls to sibling systems:

```go
const (
	EventModelLoaded  bus.MessageType = "model.loaded"
	EventIndexBuilt   bus.MessageType = "index.built"
	EventRecordStored bus.MessageType = "record.stored"

	CmdLoadModel  bus.MessageType = "LoadModel"
	CmdBuildIndex bus.MessageType = "BuildIndex"
)

s.bus.Publish(bus.Event{
	Type:          EventIndexBuilt,
	Source:        s.Name(),
	Timestamp:     time.Now().UTC(),
	CorrelationID: cmd.CorrelationID,
	Payload:       types.IndexBuilt{IndexID: id, BuiltAt: time.Now().UTC()},
})
```

**Bad** — imperative event names or direct calls into a sibling system:

```go
// Imperative verb used as event name + direct cross-system behavioral call
cacheSystem.Invalidate(id)
s.bus.Publish(bus.Event{Type: "do_invalidate"})
```

### 15.4 Error Values & Panic Boundaries

**Good** — return structured `*wserror.Error[Code]` via `error` with `Code`, `Message`, `Source`, and wrapped `Cause`:

```go
func (s *System) loadConfig(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, wserror.Wrap(
			system.SystemErrInitFailed,
			fmt.Sprintf("read config %q", path),
			"ModelSystem.loadConfig",
			err,
		)
	}
	return parseConfig(raw)
}
```

**Bad** — ignoring errors, panicking on expected I/O failures, or returning a typed `nil` pointer:

```go
func (s *System) loadConfig(path string) (Config, *wserror.Error[system.SystemErrorCode]) {
	raw, _ := os.ReadFile(path) // silently ignores failure
	if len(raw) == 0 {
		panic("missing config") // panics across boundary
	}
	return Config{}, nil // typed nil trap if assigned to error interface
}
```

### 15.5 Thin Entry Point & App Wiring

**Good** — `cmd/<app>/main.go` imports only `userapi` (+ stdlib) and inspects `AppErrorCode` via `userapi` aliases:

```go
app := userapi.New()
if err := app.Start(ctx, *cfgPath); err != nil {
	var appErr *userapi.Error[userapi.AppErrorCode]
	if errors.As(err, &appErr) {
		fmt.Fprintf(os.Stderr, "[%s] %s\n", appErr.Code, appErr.Message)
	}
	os.Exit(1)
}
```

**Bad** — entry point manually constructs the bus and systems or imports `ws-error-go` / `internal/`:

```go
// Reaches around userapi and wires systems manually in main.go
b := eventbus.New()
m := model.New(b)
_ = m.Initialize(ctx, "config/systems/model.json", nil)
```

### 15.6 Wire Serialization & Timestamps

**Good** — explicit `json:"snake_case"` tags and RFC 3339 UTC `time.Time` timestamps:

```go
type SnapshotEvent struct {
	SnapshotID string    `json:"snapshot_id"`
	ItemCount  int       `json:"item_count"`
	CreatedAt  time.Time `json:"created_at"`
}

ev := SnapshotEvent{
	SnapshotID: id,
	ItemCount:  len(items),
	CreatedAt:  time.Now().UTC(),
}
```

**Bad** — untagged fields, mixed casing, ambiguous epoch integers, or raw `error` fields:

```go
type SnapshotEvent struct {
	SnapshotID string // serializes as "SnapshotID", breaking snake_case contract
	CreatedAt  int64  // seconds or milliseconds? ambiguous on the wire
	LastErr    error  // loses code, severity, and source when marshaled
}
```

### 15.7 Dependency Manifests & Base Libraries

**Good** — `go.mod` + `go.sum` as sole Go authority with `$WS_ROOT/ws-cache/go/mod`, stdlib-first, tagged `ws-*-go` module:

```text
// go.mod
module github.com/owner/agent-tools

go 1.25.0
toolchain go1.25.1

require (
	github.com/ws-base-libs/ws-error-go v0.1.0
)
```

**Bad** — committed local `replace` pointing at a workshop clone, or Go module pins duplicated inside `deps.json`:

```text
// go.mod — forbidden in committed manifests
replace github.com/ws-base-libs/ws-error-go => ../ws-error-go
```

---

## Amendments

| What broke | Why | Rule | Where |
|---|---|---|---|
| *(None recorded yet — failure-mode-first entries land here per `base_tech_spec.md` §14.)* | — | — | — |

## Change Log

| Change | Where |
|---|---|
| Initial authoring + cross-spec alignment pass (out-of-tree workshops, `go.mod`/`go.sum` sole authority, dot-case events, `Cause` extension, `native_manifests`, `ws-workspaces`, `docs/spec_selection.md`, phase-gate lifecycle reviews) | All (§0–§15) |
| Final alignment & technical polish pass: tagged universal vs. `system_architecture_spec.md`-conditional sections (Intro, §1, §4, §5, §7–§9, §12–§15, D7); re-exported `CodedError` and `Error[Code]` in `pkg/userapi/app.go` so `cmd/` can inspect `AppErrorCode` (§5.2, §8.1); closed `depguard` loophole on `user_types_gen.go` with `user-types-gen-only-types` (§8.6); added `Severity` to wire `ErrorDetail` and aligned wire defaults to ISO-8601 UTC strings + `snake_case` JSON tags (§9, §15); clarified `CGO_ENABLED=1` in `scripts/test.sh` for `-race` and `test -z "$(gofmt -l .)"` for Gate 1 (§3, §13, D4, D6); noted bus-only `App.Status()` aggregation (§7, §8.2), internal-only aliased `types` packages (§6, §8.5), non-deviation status of Go's manual `types.go` fallback (§8.5), `ws-sandboxes` + legacy C++23 repo warning (§11), multi-language-only `deps.json` in §12, and generic `New[Code ~string]`/`Wrap[Code ~string]` in §13 | Intro, §1–§15 |
| Full-length restoration & strict cross-spec alignment pass: aligned universal vs. `system_architecture_spec.md`-conditional scoping across Intro, §1, §2, §4 (split Universal/Conditional tables), §5 (restored universal §5.3–§5.4 alongside conditional §5.1–§5.2), §7–§9, §12–§15, and D7; replaced invalid `*`-glob `depguard` rule with prefix-based `user-types-gen-isolation` (`list-mode: strict`, explicit `allow:` entries, `deny:` on `internal/app`/`internal/system`, plus `tools/gen_user_types.go` `/types` assertion, §8.6); restored full §8.3/§8.4 app-layer artifacts and §15.1–§15.7 Good/Bad Go code blocks; aligned §9 wire timestamps to RFC 3339 UTC `time.Time`, added concrete `ErrorSeverity`/`ErrorDetail` and `QueryCompleted` examples, and updated §15.2 `handleBuild` (`time.Now().UTC()`, `SeverityRecoverable`) and §15.6 `SnapshotEvent` (`CreatedAt time.Time`); added multi-language script naming (`scripts/*_go.sh` / `scripts/*_ui.sh`, §3 & D2); marked `config/` and `tools/gen_user_types.go` conditional in §12; expanded §13 worked example to complete Stage 2.1 + Tasks 2.1.1–2.1.3 with zero `§` pointers inside executor briefs | Intro, §1–§15 |