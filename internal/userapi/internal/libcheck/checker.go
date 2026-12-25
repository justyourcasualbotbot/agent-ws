package libcheck

import (
	"bufio"
	"bytes"
	"cmp"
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
	// localDirs maps each workspace directory to its canonical organisation.
	localDirs = []struct{ dir, org string }{
		{"ws-libs", "ws-base-libs"},
		{"ws-workspaces", "ws-workspaces"},
		{"ws-sandboxes", "ws-sandboxes"},
	}

	// langWords lists the query words that merely repeat a requested language.
	langWords = map[string][]string{
		langGo:            {"go", "golang"},
		langTypeScript:    {"typescript", "ts"},
		langCpp23:         {"cpp23", "c++23", "c++", "cpp"},
		langEmbeddedC:     {"embedded", "c"},
		langEmbeddedCpp20: {"embedded", "cpp20", "c++20", "c++", "cpp"},
		langPython:        {"python", "py"},
	}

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

// repoKey identifies a repository; both fields are lower case.
type repoKey struct{ org, name string }

func keyFor(org, name string) repoKey {
	return repoKey{org: strings.ToLower(org), name: strings.ToLower(name)}
}

// repo is the merged local and remote view of one repository.
type repo struct {
	name        string
	org         string
	description string
	url         string
	topics      []string
	localPath   string
	markers     []string
	remote      bool
}

// Run performs one library check.
func Run(ctx context.Context, req Request) (Report, error) {
	lang := strings.ToLower(strings.TrimSpace(req.Lang))
	if !slices.Contains(Languages(), lang) {
		return Report{}, InvalidQuery(fmt.Sprintf("--lang %q is not one of %s", req.Lang, strings.Join(Languages(), ", ")), nil)
	}
	keywords := parseKeywords(req.Capability, lang)
	if len(keywords) == 0 {
		return Report{}, InvalidQuery("--capability requires at least one keyword", nil)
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

	repos := map[repoKey]*repo{}
	scannedLocal, err := scanLocal(ctx, root, repos)
	if err != nil {
		return Report{}, err
	}
	byOrg := []OrgScanCount{}
	if !req.Offline {
		lister := req.Lister
		if lister == nil {
			lister = ghLister{}
		}
		byOrg, err = scanRemote(ctx, lister, orgs, repos)
		if err != nil {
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

		ScannedLocal: scannedLocal,
		ScannedByOrg: byOrg,
		Verdict:      VerdictBuildNew,
		Matches:      matchRepos(repos, keywords, lang),
	}
	for _, c := range byOrg {
		report.ScannedRemote += c.Count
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

// singular strips a plural "s". It is applied to query keywords and candidate
// words alike, so both forms of a word match the same repositories.
func singular(w string) string {
	if len(w) <= 3 || !strings.HasSuffix(w, "s") {
		return w
	}
	for _, keep := range []string{"ss", "us", "is"} {
		if strings.HasSuffix(w, keep) {
			return w
		}
	}
	return strings.TrimSuffix(w, "s")
}

// parseKeywords splits a capability query into unique singular keywords. Words
// naming the requested language are dropped unless nothing else remains.
func parseKeywords(capability, lang string) []string {
	all, capable := []string{}, []string{}
	for _, w := range words(capability) {
		if stopWords[w] {
			continue
		}
		all = append(all, singular(w))
		if !slices.Contains(langWords[lang], w) {
			capable = append(capable, singular(w))
		}
	}
	if len(capable) == 0 {
		capable = all
	}
	slices.Sort(capable)
	return slices.Compact(capable)
}

func parseOrgs(in []string) ([]string, error) {
	if in == nil {
		return DefaultOrgs(), nil
	}
	out := []string{}
	for _, org := range in {
		org = strings.TrimSpace(org)
		if org == "" || slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, org) }) {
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

// scanLocal adds every repository directory found under root and returns how
// many it examined. Absent group directories are skipped.
func scanLocal(ctx context.Context, root string, repos map[repoKey]*repo) (int, error) {
	scanned := 0
	for _, group := range localDirs {
		entries, err := os.ReadDir(filepath.Join(root, group.dir))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("scan workspace %s: %w", group.dir, err)
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return 0, fmt.Errorf("scan workspace: %w", err)
			}
			name := entry.Name()
			dir := filepath.Join(root, group.dir, name)
			if strings.HasPrefix(name, ".") {
				continue
			}
			// Stat follows symlinked checkouts.
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				continue
			}
			scanned++
			key := keyFor(group.org, name)
			if _, ok := repos[key]; ok {
				continue
			}
			repos[key] = &repo{
				name:        name,
				org:         group.org,
				description: readmeSummary(filepath.Join(dir, "README.md")),
				localPath:   group.dir + "/" + name,
				markers:     markerLangs(dir),
			}
		}
	}
	return scanned, nil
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

func scanRemote(ctx context.Context, lister RepoLister, orgs []string, repos map[repoKey]*repo) ([]OrgScanCount, error) {
	counts := make([]OrgScanCount, 0, len(orgs))
	for _, org := range orgs {
		if err := ctx.Err(); err != nil {
			return nil, remoteUnavailable("remote scan cancelled", err)
		}
		listed, err := lister.ListOrgRepos(ctx, org)
		if err != nil {
			var coded CodedError
			if errors.As(err, &coded) {
				return nil, err
			}
			return nil, remoteUnavailable(fmt.Sprintf("cannot list %s (use --offline for a local-only check)", org), err)
		}
		counts = append(counts, OrgScanCount{Org: org, Count: len(listed)})
		for _, r := range listed {
			key := keyFor(org, r.Name)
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
	return counts, nil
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
	return strings.EqualFold(r.org, "ws-workspaces") || strings.EqualFold(r.org, "ws-sandboxes")
}

func matchedKeywords(r *repo, keywords []string) []string {
	base := strings.ToLower(r.name)
	_, base = suffixLang(base)
	base = strings.TrimPrefix(base, "ws-")

	known := map[string]bool{}
	for _, w := range words(base + " " + strings.Join(r.topics, " ") + " " + r.description) {
		known[singular(w)] = true
	}
	out := []string{}
	for _, kw := range keywords {
		if known[kw] || (len(kw) >= minSubstringKW && strings.Contains(base, kw)) {
			out = append(out, kw)
		}
	}
	return out
}

// matchRepos returns matches ordered by matched keyword count, name, then org.
func matchRepos(repos map[repoKey]*repo, keywords []string, lang string) []Match {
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
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Org, b.Org))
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
	writeScanned(&b, report)
	for _, m := range report.Matches {
		name := m.Name
		if m.Org != "" {
			name = m.Org + "/" + m.Name
		}
		fmt.Fprintf(&b, "MATCH: %s [%s] source=%s matched=%s",
			name, strings.Join(m.Languages, ","), m.Source, strings.Join(m.MatchedKeywords, ","))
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

func writeScanned(b *strings.Builder, report Report) {
	fmt.Fprintf(b, "SCANNED: local=%d remote=%d", report.ScannedLocal, report.ScannedRemote)
	if report.Offline {
		b.WriteString(" (offline)\n")
		return
	}
	counts := make([]string, 0, len(report.ScannedByOrg))
	for _, c := range report.ScannedByOrg {
		counts = append(counts, fmt.Sprintf("%s=%d", c.Org, c.Count))
	}
	fmt.Fprintf(b, " (%s)\n", strings.Join(counts, ", "))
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
