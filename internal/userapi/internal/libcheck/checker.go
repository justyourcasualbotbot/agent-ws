package libcheck

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	langGo            = "go"
	langTypeScript    = "typescript"
	langCpp23         = "cpp23"
	langEmbeddedC     = "embedded-c"
	langEmbeddedCpp20 = "embedded-cpp20"
	langPython        = "python"

	ghTimeout      = 30 * time.Second
	readmeLimit    = 16 << 10
	textDescLimit  = 160
	minSubstringKW = 3
)

var (
	localDirs = []string{"ws-libs", "ws-workspaces", "ws-sandboxes"}

	// legacyCpp23 lists repositories that predate the language-suffix convention.
	legacyCpp23 = map[string]bool{"ws-error": true, "ws-eventbus": true, "ws-config": true}

	// langSuffixes is ordered so that longer suffixes are tried first.
	langSuffixes = []string{langEmbeddedCpp20, langEmbeddedC, langTypeScript, langCpp23, langPython, langGo}

	topicLangs = map[string]string{
		"go": langGo, "golang": langGo,
		"typescript": langTypeScript,
		"cpp23":      langCpp23, "cxx23": langCpp23,
		"embedded-c":     langEmbeddedC,
		"embedded-cpp20": langEmbeddedCpp20,
		"python":         langPython,
	}

	descLangs = []struct {
		lang    string
		pattern *regexp.Regexp
	}{
		{langEmbeddedCpp20, regexp.MustCompile(`(?i)\bembedded c\+\+ ?20\b`)},
		{langEmbeddedC, regexp.MustCompile(`(?i)\bembedded c(?:99|11|17|23)?(?:[^+\w]|$)`)},
		{langCpp23, regexp.MustCompile(`(?i)\bc\+\+ ?23\b`)},
		{langTypeScript, regexp.MustCompile(`(?i)\btypescript\b`)},
		{langPython, regexp.MustCompile(`(?i)\bpython\b`)},
		{langGo, regexp.MustCompile(`(?i:\bgolang\b)|\bGo (?:module|library|package|1\.\d+)\b`)},
	}

	stopWords = map[string]bool{
		"a": true, "an": true, "and": true, "for": true, "in": true,
		"of": true, "or": true, "the": true, "to": true, "with": true,
	}

	orgPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)
)

// repo is the merged local and remote view of one repository.
type repo struct {
	name        string
	org         string
	description string
	url         string
	topics      []string
	localPath   string
	localDir    string
	markers     []string
	remote      bool
}

// Run performs one library check.
func Run(ctx context.Context, req Request) (Report, error) {
	keywords := parseKeywords(req.Capability)
	if len(keywords) == 0 {
		return Report{}, InvalidQuery("--capability requires at least one keyword", nil)
	}
	lang := strings.ToLower(strings.TrimSpace(req.Lang))
	if !slices.Contains(Languages(), lang) {
		return Report{}, InvalidQuery(fmt.Sprintf("--lang %q is not one of %s", req.Lang, strings.Join(Languages(), ", ")), nil)
	}
	orgs, err := parseOrgs(req.Orgs)
	if err != nil {
		return Report{}, err
	}
	root, err := resolveRoot(req.WSRoot)
	if err != nil {
		return Report{}, err
	}
	if req.Offline {
		orgs = []string{}
		if info, statErr := os.Stat(root); statErr != nil || !info.IsDir() {
			return Report{}, InvalidQuery(fmt.Sprintf("--offline needs an existing workspace root, %q is not a directory", root), statErr)
		}
	}

	repos := map[string]*repo{}
	if err := scanLocal(ctx, root, repos); err != nil {
		return Report{}, err
	}
	if !req.Offline {
		lister := req.Lister
		if lister == nil {
			lister = ghLister{}
		}
		if err := scanRemote(ctx, lister, orgs, repos); err != nil {
			return Report{}, err
		}
	}

	report := Report{
		Capability: strings.TrimSpace(req.Capability),
		Keywords:   keywords,
		Lang:       lang,
		Offline:    req.Offline,
		Orgs:       orgs,
		WSRoot:     root,
		Verdict:    VerdictBuildNew,
		Matches:    matchRepos(repos, keywords, lang),
	}
	if len(report.Matches) > 0 {
		report.Verdict = VerdictReviewAndExtend
		report.Rule = ExtendRule
	}
	return report, nil
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+'
	})
}

// parseKeywords splits a capability query and adds the singular of plural words.
func parseKeywords(capability string) []string {
	out := []string{}
	for _, w := range words(capability) {
		if stopWords[w] {
			continue
		}
		if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
			out = append(out, strings.TrimSuffix(w, "s"))
		}
		out = append(out, w)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func parseOrgs(in []string) ([]string, error) {
	if in == nil {
		return DefaultOrgs(), nil
	}
	out := []string{}
	for _, org := range in {
		org = strings.TrimSpace(org)
		if org == "" || slices.Contains(out, org) {
			continue
		}
		if !orgPattern.MatchString(org) {
			return nil, InvalidQuery(fmt.Sprintf("--orgs entry %q is not a GitHub organisation name", org), nil)
		}
		out = append(out, org)
	}
	if len(out) == 0 {
		return nil, InvalidQuery("--orgs requires at least one organisation", nil)
	}
	return out, nil
}

func resolveRoot(root string) (string, error) {
	if root == "" {
		root = os.Getenv("WS_ROOT")
	}
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", InvalidQuery("cannot resolve the home directory; pass --ws-root", err)
		}
		root = filepath.Join(home, "ws")
	}
	return filepath.Clean(root), nil
}

// scanLocal adds every repository directory found under root. Absent group
// directories are skipped.
func scanLocal(ctx context.Context, root string, repos map[string]*repo) error {
	for _, group := range localDirs {
		entries, err := os.ReadDir(filepath.Join(root, group))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("scan workspace %s: %w", group, err)
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("scan workspace: %w", err)
			}
			name := entry.Name()
			dir := filepath.Join(root, group, name)
			if strings.HasPrefix(name, ".") {
				continue
			}
			// Stat follows symlinked checkouts.
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				continue
			}
			key := strings.ToLower(name)
			if _, ok := repos[key]; ok {
				continue
			}
			repos[key] = &repo{
				name:        name,
				description: readmeSummary(filepath.Join(dir, "README.md")),
				localPath:   group + "/" + name,
				localDir:    group,
				markers:     markerLangs(dir),
			}
		}
	}
	return nil
}

func markerLangs(dir string) []string {
	out := []string{}
	for _, m := range []struct{ file, lang string }{
		{"go.mod", langGo},
		{"tsconfig.json", langTypeScript},
		{"pyproject.toml", langPython},
	} {
		if _, err := os.Stat(filepath.Join(dir, m.file)); err == nil {
			out = append(out, m.lang)
		}
	}
	return out
}

// readmeSummary returns the first prose paragraph of a README, or "".
func readmeSummary(path string) string {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	var para []string
	fenced := false
	scanner := bufio.NewScanner(io.LimitReader(f, readmeLimit))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		}
		prose := !fenced && line != "" && !strings.ContainsAny(line[:1], "#<![`|=-")
		if prose {
			para = append(para, strings.TrimLeft(line, "> "))
		} else if len(para) > 0 {
			break
		}
	}
	return strings.Join(para, " ")
}

func scanRemote(ctx context.Context, lister RepoLister, orgs []string, repos map[string]*repo) error {
	for _, org := range orgs {
		if err := ctx.Err(); err != nil {
			return remoteUnavailable("remote scan cancelled", err)
		}
		listed, err := lister.ListOrgRepos(ctx, org)
		if err != nil {
			var coded CodedError
			if errors.As(err, &coded) {
				return err
			}
			return remoteUnavailable(fmt.Sprintf("cannot list %s (use --offline for a local-only check)", org), err)
		}
		for _, r := range listed {
			key := strings.ToLower(r.Name)
			known, ok := repos[key]
			if !ok {
				known = &repo{name: r.Name}
				repos[key] = known
			}
			if known.remote {
				continue
			}
			known.remote = true
			known.name = r.Name
			known.org = org
			known.url = r.URL
			known.topics = r.Topics
			if strings.TrimSpace(r.Description) != "" {
				known.description = r.Description
			}
		}
	}
	return nil
}

// suffixLang returns the language named by a repository suffix and the name
// without that suffix.
func suffixLang(name string) (lang, base string) {
	for _, l := range langSuffixes {
		if trimmed, ok := strings.CutSuffix(name, "-"+l); ok {
			return l, trimmed
		}
	}
	return "", name
}

// languages classifies a repository. A name suffix or legacy name is
// authoritative; otherwise topics, description and marker files are combined.
func languages(r *repo) []string {
	name := strings.ToLower(r.name)
	if lang, _ := suffixLang(name); lang != "" && strings.HasPrefix(name, "ws-") {
		return []string{lang}
	}
	if legacyCpp23[name] {
		return []string{langCpp23}
	}
	out := append([]string{}, r.markers...)
	for _, topic := range r.topics {
		if lang, ok := topicLangs[strings.ToLower(topic)]; ok {
			out = append(out, lang)
		}
	}
	for _, d := range descLangs {
		if d.pattern.MatchString(r.description) {
			out = append(out, d.lang)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// languageNeutral reports whether a repository is a workspace or sandbox
// environment, which serves any language when none can be inferred.
func languageNeutral(r *repo) bool {
	for _, group := range []string{r.org, r.localDir} {
		if group == "ws-workspaces" || group == "ws-sandboxes" {
			return true
		}
	}
	return false
}

func matchedKeywords(r *repo, keywords []string) []string {
	base := strings.ToLower(r.name)
	_, base = suffixLang(base)
	base = strings.TrimPrefix(base, "ws-")

	known := map[string]bool{}
	for _, w := range words(base + " " + strings.Join(r.topics, " ") + " " + r.description) {
		known[w] = true
	}
	out := []string{}
	for _, kw := range keywords {
		if known[kw] || (len(kw) >= minSubstringKW && strings.Contains(base, kw)) {
			out = append(out, kw)
		}
	}
	return out
}

// matchRepos returns matches ordered by matched keyword count, then name.
func matchRepos(repos map[string]*repo, keywords []string, lang string) []Match {
	out := []Match{}
	for _, r := range repos {
		langs := languages(r)
		if !slices.Contains(langs, lang) && (len(langs) != 0 || !languageNeutral(r)) {
			continue
		}
		hits := matchedKeywords(r, keywords)
		if len(hits) == 0 {
			continue
		}
		source := SourceLocal
		switch {
		case r.remote && r.localPath != "":
			source = SourceBoth
		case r.remote:
			source = SourceRemote
		}
		out = append(out, Match{
			Name:            sanitize(r.name),
			Org:             r.org,
			Source:          source,
			Languages:       langs,
			Description:     sanitize(r.description),
			URL:             sanitize(r.url),
			LocalPath:       sanitize(r.localPath),
			MatchedKeywords: hits,
		})
	}
	slices.SortFunc(out, func(a, b Match) int {
		if d := len(b.MatchedKeywords) - len(a.MatchedKeywords); d != 0 {
			return d
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

// sanitize collapses whitespace and drops control and format characters, so
// that repository metadata cannot inject terminal escapes.
func sanitize(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}

// FormatText renders a report as terse plain text without ANSI codes.
func FormatText(report Report) string {
	var b strings.Builder
	scope := "local+remote"
	if report.Offline {
		scope = "local-only"
	}
	fmt.Fprintf(&b, "VERDICT: %s\n", report.Verdict)
	fmt.Fprintf(&b, "QUERY: keywords=%s lang=%s scope=%s\n", strings.Join(report.Keywords, ","), report.Lang, scope)
	for _, m := range report.Matches {
		fmt.Fprintf(&b, "MATCH: %s [%s] source=%s", m.Name, strings.Join(m.Languages, ","), m.Source)
		if m.URL != "" {
			fmt.Fprintf(&b, " url=%s", m.URL)
		}
		if m.LocalPath != "" {
			fmt.Fprintf(&b, " path=%s", m.LocalPath)
		}
		b.WriteByte('\n')
		if desc := []rune(m.Description); len(desc) > textDescLimit {
			fmt.Fprintf(&b, "  %s...\n", string(desc[:textDescLimit]))
		} else if len(desc) > 0 {
			fmt.Fprintf(&b, "  %s\n", m.Description)
		}
	}
	if report.Rule != "" {
		fmt.Fprintf(&b, "RULE: %s\n", report.Rule)
	}
	return b.String()
}

// FormatJSON renders a report as indented snake_case JSON with a trailing newline.
func FormatJSON(report Report) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		return nil, fmt.Errorf("encode report: %w", err)
	}
	return b.Bytes(), nil
}

// ghLister lists repositories through the GitHub CLI.
type ghLister struct{}

// ListOrgRepos implements RepoLister.
func (ghLister) ListOrgRepos(ctx context.Context, org string) ([]RemoteRepo, error) {
	ctx, cancel := context.WithTimeout(ctx, ghTimeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "gh", "repo", "list", org, "--limit", "200",
		"--json", "name,description,url,repositoryTopics")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "NO_COLOR=1", "CLICOLOR_FORCE=0")
	cmd.WaitDelay = time.Second

	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = ctxErr
		}
		msg := fmt.Sprintf("gh repo list %s failed (check `gh auth status`, or use --offline)", org)
		if detail, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n"); detail != "" {
			msg += ": " + sanitize(detail)
		}
		return nil, remoteUnavailable(msg, err)
	}
	repos, err := parseRepos(stdout.Bytes())
	if err != nil {
		return nil, remoteUnavailable(fmt.Sprintf("unreadable gh output for %s", org), err)
	}
	return repos, nil
}

// topicName accepts a topic encoded either as a string or as {"name": "..."}.
type topicName string

// UnmarshalJSON implements json.Unmarshaler.
func (t *topicName) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*t = topicName(s)
		return nil
	}
	var obj struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("decode repository topic: %w", err)
	}
	*t = topicName(obj.Name)
	return nil
}

func parseRepos(data []byte) ([]RemoteRepo, error) {
	var raw []struct {
		Name        string      `json:"name"`
		Description string      `json:"description"`
		URL         string      `json:"url"`
		Topics      []topicName `json:"repositoryTopics"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("decode repository list: %w", err)
	}
	out := make([]RemoteRepo, 0, len(raw))
	for _, r := range raw {
		topics := make([]string, 0, len(r.Topics))
		for _, t := range r.Topics {
			topics = append(topics, string(t))
		}
		out = append(out, RemoteRepo{Name: r.Name, Description: r.Description, URL: r.URL, Topics: topics})
	}
	return out, nil
}
