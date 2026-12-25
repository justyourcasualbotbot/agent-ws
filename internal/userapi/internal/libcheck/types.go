package libcheck

import "context"

// Verdict is the outcome of a library check.
type Verdict string

const (
	// VerdictBuildNew means no existing repository covers the capability.
	VerdictBuildNew Verdict = "build_new"
	// VerdictReviewAndExtend means at least one existing repository matched.
	VerdictReviewAndExtend Verdict = "review_and_extend"
)

// ExtendRule is the standing guardrail attached to every review_and_extend verdict.
const ExtendRule = "review and extend via additive backward-compatible PR; do not delete existing APIs unless explicitly instructed; flag major issues"

// Match sources.
const (
	SourceLocal  = "local"
	SourceRemote = "remote"
	SourceBoth   = "both"
)

// RemoteRepo is one repository as reported by a RepoLister.
type RemoteRepo struct {
	Name        string
	Description string
	URL         string
	Topics      []string
}

// RepoLister lists the repositories of a GitHub organisation.
type RepoLister interface {
	ListOrgRepos(ctx context.Context, org string) ([]RemoteRepo, error)
}

// Request describes one library check.
type Request struct {
	// Capability holds comma- or space-separated keywords.
	Capability string
	// Lang is one of the tokens returned by Languages.
	Lang string
	// Orgs lists the GitHub organisations to scan; nil selects DefaultOrgs.
	Orgs []string
	// WSRoot is the workspace root; empty selects $WS_ROOT, then ~/ws.
	WSRoot string
	// Offline skips the remote scan.
	Offline bool
	// Lister performs the remote scan; nil selects the gh CLI adapter.
	Lister RepoLister
}

// Match is one repository that covers part of the requested capability.
type Match struct {
	Name            string   `json:"name"`
	Org             string   `json:"org"`
	Source          string   `json:"source"`
	Languages       []string `json:"languages"`
	Description     string   `json:"description"`
	URL             string   `json:"url"`
	LocalPath       string   `json:"local_path"`
	MatchedKeywords []string `json:"matched_keywords"`
}

// OrgScanCount is the number of repositories listed for one organisation.
type OrgScanCount struct {
	Org   string `json:"org"`
	Count int    `json:"count"`
}

// Report is the deterministic result of a library check.
type Report struct {
	Capability string   `json:"capability"`
	Keywords   []string `json:"keywords"`
	Lang       string   `json:"lang"`
	Offline    bool     `json:"offline"`
	Orgs       []string `json:"orgs"`
	WSRoot     string   `json:"ws_root"`
	// ScannedLocal counts the local repository directories examined.
	ScannedLocal int `json:"scanned_local"`
	// ScannedRemote counts the repositories listed across Orgs.
	ScannedRemote int `json:"scanned_remote"`
	// ScannedByOrg breaks ScannedRemote down in the order of Orgs.
	ScannedByOrg []OrgScanCount `json:"scanned_by_org"`
	Verdict      Verdict        `json:"verdict"`
	Rule         string         `json:"rule"`
	Matches      []Match        `json:"matches"`
}

// DefaultOrgs returns the organisations scanned when none are requested.
func DefaultOrgs() []string {
	return []string{"ws-base-libs", "ws-workspaces", "ws-sandboxes"}
}

// Languages returns the accepted language tokens.
func Languages() []string {
	return []string{"go", "typescript", "cpp23", "embedded-c", "embedded-cpp20", "python"}
}
