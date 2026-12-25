package libcheck

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"
)

type fakeLister struct {
	repos map[string][]RemoteRepo
	err   error
	calls *[]string
}

func (f fakeLister) ListOrgRepos(_ context.Context, org string) ([]RemoteRepo, error) {
	if f.calls != nil {
		*f.calls = append(*f.calls, org)
	}
	return f.repos[org], f.err
}

func fixtureLister() fakeLister {
	return fakeLister{repos: map[string][]RemoteRepo{
		"ws-base-libs": {
			{Name: "ws-error-go", Description: "Go structured error values", URL: "u/ws-error-go", Topics: []string{"go", "error-handling"}},
			{Name: "ws-error", Description: "Universal C++23 error contract", URL: "u/ws-error"},
			{Name: "ws-eventbus", Description: "Typed pub/sub", URL: "u/ws-eventbus"},
			{Name: "ws-config", Description: "JSON config loading", URL: "u/ws-config"},
			{Name: "ws-error-cpp23", Description: "C++23 error primitives", URL: "u/ws-error-cpp23"},
			{Name: "ws-error-typescript", Description: "TypeScript error values", URL: "u/ws-error-typescript"},
			{Name: "ws-error-embedded-c", Description: "Embedded C17 error contract", URL: "u/ws-error-embedded-c"},
			{Name: "ws-bus-embedded-cpp20", Description: "Zero-heap message bus", URL: "u/ws-bus-embedded-cpp20"},
		},
		"ws-workspaces": {
			{Name: "stm32", Description: "Containerized STM32 development workspace", URL: "u/stm32"},
		},
	}}
}

func names(r Report) []string {
	out := []string{}
	for _, m := range r.Matches {
		out = append(out, m.Name)
	}
	return out
}

func mustRun(t *testing.T, req Request) Report {
	t.Helper()
	report, err := Run(context.Background(), req)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return report
}

func writeRepo(t *testing.T, root, group, name string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, group, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for file, body := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLanguageDisambiguation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capability, lang string
		want             []string
	}{
		{"error", "go", []string{"ws-error-go"}},
		{"error", "cpp23", []string{"ws-error", "ws-error-cpp23"}},
		{"error", "typescript", []string{"ws-error-typescript"}},
		{"error", "embedded-c", []string{"ws-error-embedded-c"}},
		{"bus", "embedded-cpp20", []string{"ws-bus-embedded-cpp20"}},
		{"event bus", "cpp23", []string{"ws-eventbus"}},
		{"event bus", "go", []string{}},
		{"config", "go", []string{}},
		{"config", "cpp23", []string{"ws-config"}},
		{"errors", "python", []string{}},
		{"stm32", "go", []string{"stm32"}},
		{"quantum flux", "go", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.capability+"/"+tt.lang, func(t *testing.T) {
			t.Parallel()
			report := mustRun(t, Request{Capability: tt.capability, Lang: tt.lang, WSRoot: t.TempDir(), Lister: fixtureLister()})
			if got := names(report); !slices.Equal(got, tt.want) {
				t.Fatalf("matches = %v, want %v", got, tt.want)
			}
			wantVerdict, wantRule := VerdictBuildNew, ""
			if len(tt.want) > 0 {
				wantVerdict, wantRule = VerdictReviewAndExtend, ExtendRule
			}
			if report.Verdict != wantVerdict || report.Rule != wantRule {
				t.Fatalf("verdict = %q rule = %q", report.Verdict, report.Rule)
			}
		})
	}
}

func TestLocalRemoteMergeAndOffline(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeRepo(t, root, "ws-libs", "ws-error-go", map[string]string{"README.md": "# x\n\nLocal error text.\n"})
	writeRepo(t, root, "ws-libs", "errkit", map[string]string{"go.mod": "module errkit\n", "README.md": "# errkit\n\n[![ci](x)](y)\n\nTiny error\nhelpers.\n"})
	writeRepo(t, root, "ws-libs", "ws-error", nil)
	writeRepo(t, root, "ws-libs", ".hidden-error-go", nil)

	report := mustRun(t, Request{Capability: "error", Lang: "go", WSRoot: root, Lister: fixtureLister()})
	if got := names(report); !slices.Equal(got, []string{"errkit", "ws-error-go"}) {
		t.Fatalf("matches = %v", got)
	}
	if m := report.Matches[1]; m.Source != SourceBoth || m.LocalPath != "ws-libs/ws-error-go" || m.URL != "u/ws-error-go" || m.Description != "Go structured error values" {
		t.Fatalf("merged match = %+v", m)
	}
	if m := report.Matches[0]; m.Source != SourceLocal || m.Description != "Tiny error helpers." {
		t.Fatalf("local match = %+v", m)
	}

	calls := []string{}
	offline := mustRun(t, Request{Capability: "error", Lang: "cpp23", WSRoot: root, Offline: true, Lister: fakeLister{calls: &calls}})
	if got := names(offline); !slices.Equal(got, []string{"ws-error"}) || len(calls) != 0 || len(offline.Orgs) != 0 {
		t.Fatalf("offline matches = %v calls = %v orgs = %v", got, calls, offline.Orgs)
	}
}

func TestInvalidQuery(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	tests := map[string]Request{
		"empty capability": {Capability: " , ", Lang: "go"},
		"stop words only":  {Capability: "the and", Lang: "go"},
		"missing lang":     {Capability: "error"},
		"unknown lang":     {Capability: "error", Lang: "rust"},
		"bad org":          {Capability: "error", Lang: "go", Orgs: []string{"--web"}},
		"no org":           {Capability: "error", Lang: "go", Orgs: []string{""}},
		"offline no root":  {Capability: "error", Lang: "go", Offline: true, WSRoot: filepath.Join(root, "absent")},
	}
	for name, req := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if req.WSRoot == "" {
				req.WSRoot = root
			}
			req.Lister = fakeLister{}
			_, err := Run(context.Background(), req)
			var coded *wserror.Error[ErrorCode]
			if !errors.As(err, &coded) || coded.Code != ErrInvalidQuery || coded.Code.Severity() != "recoverable" {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func assertRemoteUnavailable(t *testing.T, err error) {
	t.Helper()
	var coded *wserror.Error[ErrorCode]
	if !errors.As(err, &coded) || coded.Code != ErrRemoteUnavailable || coded.Code.Severity() != "degraded" {
		t.Fatalf("err = %v, want RemoteUnavailable", err)
	}
}

func TestRemoteFailureAndCancellation(t *testing.T) {
	t.Parallel()
	req := Request{Capability: "error", Lang: "go", WSRoot: t.TempDir(), Lister: fakeLister{err: errors.New("boom")}}
	_, err := Run(context.Background(), req)
	assertRemoteUnavailable(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = Run(ctx, req)
	assertRemoteUnavailable(t, err)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestGHListerMissingBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := ghLister{}.ListOrgRepos(context.Background(), "ws-base-libs")
	assertRemoteUnavailable(t, err)
}

func TestGHListerOutput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/usr/bin:/bin")
	script := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	script(`echo "not logged in" >&2; exit 4`)
	_, err := ghLister{}.ListOrgRepos(context.Background(), "o")
	assertRemoteUnavailable(t, err)
	if !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("err = %v", err)
	}

	script(`[ "$*" = "repo list o --limit 200 --json name,description,url,repositoryTopics" ] || { echo "bad argv: $*" >&2; exit 9; }
echo '[]'`)
	if _, err = (ghLister{}).ListOrgRepos(context.Background(), "o"); err != nil {
		t.Fatalf("argv: %v", err)
	}

	script(`sleep 10`)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = ghLister{}.ListOrgRepos(ctx, "o")
	assertRemoteUnavailable(t, err)
	if elapsed := time.Since(start); elapsed > 5*time.Second || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("elapsed = %v err = %v", elapsed, err)
	}

	script(`echo '<html>'`)
	_, err = ghLister{}.ListOrgRepos(context.Background(), "o")
	assertRemoteUnavailable(t, err)
}

func TestParseReposTopicShapes(t *testing.T) {
	t.Parallel()
	repos, err := parseRepos([]byte(`[{"name":"a","repositoryTopics":["go"]},{"name":"b","repositoryTopics":[{"name":"c17"}]},{"name":"c","repositoryTopics":null}]`))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(repos[0].Topics, []string{"go"}) || !slices.Equal(repos[1].Topics, []string{"c17"}) || len(repos[2].Topics) != 0 {
		t.Fatalf("repos = %+v", repos)
	}
}

func TestFormatters(t *testing.T) {
	t.Parallel()
	lister := fakeLister{repos: map[string][]RemoteRepo{"ws-base-libs": {
		{Name: "ws-error-go", Description: "bad \x1b[31merror\u202e\n " + strings.Repeat("x", 300)},
	}}}
	report := mustRun(t, Request{Capability: "error", Lang: "go", WSRoot: t.TempDir(), Lister: lister})
	text := FormatText(report)
	if strings.ContainsRune(text, '\x1b') || strings.ContainsRune(text, '\u202e') || !strings.Contains(text, "...\n") {
		t.Fatalf("text = %q", text)
	}
	out, err := FormatJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"capability", "keywords", "lang", "offline", "orgs", "ws_root", "scanned_local", "scanned_remote", "scanned_by_org", "verdict", "rule", "matches"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("missing key %q in %s", key, out)
		}
	}
}

func TestSameNameAcrossOrgs(t *testing.T) {
	t.Parallel()
	lister := fakeLister{repos: map[string][]RemoteRepo{
		"org-a": {{Name: "cache", Description: "Cache", Topics: []string{"typescript"}}},
		"org-b": {{Name: "cache", Description: "Cache", Topics: []string{"go"}}},
	}}
	for _, orgs := range [][]string{{"org-a", "org-b"}, {"org-b", "org-a"}} {
		report := mustRun(t, Request{Capability: "cache", Lang: "go", Orgs: orgs, WSRoot: t.TempDir(), Lister: lister})
		if report.Verdict != VerdictReviewAndExtend || len(report.Matches) != 1 || report.Matches[0].Org != "org-b" {
			t.Fatalf("orgs %v: report = %+v", orgs, report)
		}
		if report.ScannedRemote != 2 || report.ScannedByOrg[0] != (OrgScanCount{Org: orgs[0], Count: 1}) {
			t.Fatalf("orgs %v: counts = %+v", orgs, report.ScannedByOrg)
		}
	}
}

func TestSameNameAcrossLocalDirs(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeRepo(t, root, "ws-libs", "dup", map[string]string{"tsconfig.json": "{}", "README.md": "Caching.\n"})
	writeRepo(t, root, "ws-workspaces", "dup", map[string]string{"go.mod": "module dup\n", "README.md": "Library for caching.\n"})

	report := mustRun(t, Request{Capability: "caching", Lang: "go", WSRoot: root, Offline: true})
	if report.ScannedLocal != 2 || len(report.Matches) != 1 {
		t.Fatalf("report = %+v", report)
	}
	if m := report.Matches[0]; m.Org != "ws-workspaces" || m.LocalPath != "ws-workspaces/dup" {
		t.Fatalf("match = %+v", m)
	}
	if text := FormatText(report); !strings.Contains(text, "SCANNED: local=2 remote=0 (offline)\n") ||
		!strings.Contains(text, "MATCH: ws-workspaces/dup [go] source=local matched=caching path=") {
		t.Fatalf("text = %q", text)
	}
}

func TestLocalMergesOnlyWithOwnOrg(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeRepo(t, root, "ws-libs", "ws-error-go", nil)
	lister := fakeLister{repos: map[string][]RemoteRepo{"other": {{Name: "ws-error-go", URL: "u/other"}}}}
	report := mustRun(t, Request{Capability: "error", Lang: "go", Orgs: []string{"other"}, WSRoot: root, Lister: lister})
	if len(report.Matches) != 2 ||
		report.Matches[0].Org != "other" || report.Matches[0].Source != SourceRemote ||
		report.Matches[1].Org != "ws-base-libs" || report.Matches[1].Source != SourceLocal {
		t.Fatalf("matches = %+v", report.Matches)
	}
}

func TestKeywordCountOrdering(t *testing.T) {
	t.Parallel()
	lister := fakeLister{repos: map[string][]RemoteRepo{"ws-base-libs": {
		{Name: "ws-aaa-go", Description: "Cache helpers"},
		{Name: "ws-zzz-go", Description: "Cache store"},
	}}}
	report := mustRun(t, Request{Capability: "cache store", Lang: "go", WSRoot: t.TempDir(), Lister: lister})
	if got := names(report); !slices.Equal(got, []string{"ws-zzz-go", "ws-aaa-go"}) {
		t.Fatalf("matches = %v", got)
	}
}

func TestLanguageInference(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeRepo(t, root, "ws-libs", "tslib", map[string]string{"tsconfig.json": "{}", "README.md": "Widget.\n"})
	writeRepo(t, root, "ws-libs", "pylib", map[string]string{"pyproject.toml": "", "README.md": "Widget.\n"})
	lister := fakeLister{repos: map[string][]RemoteRepo{"ws-base-libs": {
		{Name: "golib", Description: "Widget", Topics: []string{"golang"}},
	}}}
	for lang, want := range map[string]string{"go": "golib", "typescript": "tslib", "python": "pylib"} {
		report := mustRun(t, Request{Capability: "widget", Lang: lang, WSRoot: root, Lister: lister})
		if got := names(report); !slices.Equal(got, []string{want}) {
			t.Errorf("%s: matches = %v, want %s", lang, got, want)
		}
	}
}

func TestParseKeywords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capability, lang string
		want             []string
	}{
		{"go logging", "go", []string{"logging"}},
		{"Golang logging", "go", []string{"logging"}},
		{"ts logging", "typescript", []string{"logging"}},
		{"C++23 c++ cpp logging", "cpp23", []string{"logging"}},
		{"py logging", "python", []string{"logging"}},
		{"embedded-c bus", "embedded-c", []string{"bus"}},
		{"embedded cpp20 bus", "embedded-cpp20", []string{"bus"}},
		{"go logging", "python", []string{"go", "logging"}},
		{"go", "go", []string{"go"}},
		{"errors error", "go", []string{"error"}},
		{"status bus class redis logs", "go", []string{"bus", "class", "log", "redis", "status"}},
	}
	for _, tt := range tests {
		if got := parseKeywords(tt.capability, tt.lang); !slices.Equal(got, tt.want) {
			t.Errorf("parseKeywords(%q, %q) = %v, want %v", tt.capability, tt.lang, got, tt.want)
		}
	}
}
