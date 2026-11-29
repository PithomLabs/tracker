// Package probe inspects an arbitrary folder and drafts a Tracker project
// manifest for owner review. It only reads; it never adopts, imports, or
// executes anything. All heuristics are generic (filenames, directories,
// toolchain markers) — no project taxonomy is assumed.
package probe

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/git"
)

// Candidate is one ranked planning-document candidate.
type Candidate struct {
	Path    string   `json:"path"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
}

// Result is a full folder inspection.
type Result struct {
	Folder     string               `json:"folder"`
	Name       string               `json:"name"`
	IsGit      bool                 `json:"is_git"`
	Branch     string               `json:"branch,omitempty"`
	HEAD       string               `json:"head,omitempty"`
	Remote     string               `json:"remote,omitempty"`
	Clean      bool                 `json:"clean"`
	Signals    []string             `json:"signals,omitempty"`
	Candidates []Candidate          `json:"candidates"`
	Tests      []domain.TestCommand `json:"suggested_tests,omitempty"`
}

var (
	mdRe            = regexp.MustCompile(`(?i)\.m(ark)?d(own)?$`)
	skipDirs        = map[string]bool{".git": true, "node_modules": true, "target": true, "dist": true, "build": true, "vendor": true, "__pycache__": true, ".venv": true, "venv": true, ".tracker": true, "coverage": true}
	maxDepth        = 4
	maxScanned      = 2000
	maxDraftSources = 10
)

// toolchain markers: file -> {description, suggested test commands}.
var toolchains = []struct {
	file  string
	tool  string
	tests [][]string
}{
	{"go.mod", "go", [][]string{{"go", "vet", "./..."}, {"go", "test", "./..."}}},
	{"Cargo.toml", "rust", [][]string{{"cargo", "test"}}},
	{"package.json", "node", [][]string{{"npm", "test"}}},
	{"pyproject.toml", "python", [][]string{{"pytest"}}},
	{"requirements.txt", "python", [][]string{{"pytest"}}},
	{"pom.xml", "java-maven", [][]string{{"mvn", "test"}}},
	{"build.gradle", "java-gradle", [][]string{{"./gradlew", "test"}}},
	{"CMakeLists.txt", "cmake", nil},
	{"Makefile", "make", nil},
	{"Taskfile.yml", "taskfile", nil},
	{"Dockerfile", "docker", nil},
}

// Inspect reads folder and returns a ranked inspection result.
func Inspect(folder, name string) (*Result, error) {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("probe: %s is not a directory", folder)
	}
	if name == "" {
		name = sanitize(filepath.Base(abs))
	}
	r := &Result{Folder: abs, Name: sanitize(name)}
	if git.IsRepo(abs) {
		r.IsGit = true
		r.Branch, _ = git.Branch(abs)
		r.HEAD, _ = git.HEAD(abs)
		r.Remote = git.Remote(abs)
		if st, err := git.Status(abs); err == nil {
			r.Clean = strings.TrimSpace(st) == ""
		}
	}
	for _, tc := range toolchains {
		if _, err := os.Stat(filepath.Join(abs, tc.file)); err == nil {
			r.Signals = append(r.Signals, fmt.Sprintf("%s (%s)", tc.file, tc.tool))
			for _, argv := range tc.tests {
				r.Tests = append(r.Tests, domain.TestCommand{
					Name: tc.tool + "-" + argv[0], Argv: argv, Suggested: true,
				})
			}
		}
	}
	if _, err := os.Stat(filepath.Join(abs, ".github", "workflows")); err == nil {
		r.Signals = append(r.Signals, ".github/workflows (ci)")
	}
	r.Candidates = scanDocs(abs)
	return r, nil
}

// DraftManifest renders the inspection as a project manifest for review.
// Sources take the top-ranked candidates; tests stay suggested-only.
func (r *Result) DraftManifest() domain.Project {
	p := domain.Project{
		Name:          r.Name,
		Repos:         []domain.RepoRef{{Name: r.Name, Path: r.Folder, Remote: r.Remote}},
		PolicyVersion: "v1.0.0",
		TestCommands:  r.Tests,
	}
	for i, c := range r.Candidates {
		if i >= maxDraftSources {
			break
		}
		p.RoadmapSources = append(p.RoadmapSources, domain.RoadmapSource{Path: c.Path, Kind: "markdown"})
	}
	return p
}

func scanDocs(root string) []Candidate {
	var out []Candidate
	scanned := 0
	_ = filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
		if err != nil || scanned >= maxScanned {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if skipDirs[e.Name()] {
				return filepath.SkipDir
			}
			if rel != "." && strings.Count(rel, string(os.PathSeparator)) >= maxDepth {
				return filepath.SkipDir
			}
			return nil
		}
		scanned++
		if !mdRe.MatchString(e.Name()) {
			return nil
		}
		slash := filepath.ToSlash(rel)
		score, reasons := scoreDoc(slash, strings.ToLower(e.Name()))
		out = append(out, Candidate{Path: slash, Score: score, Reasons: reasons})
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Path < out[j].Path
	})
	return out
}

func scoreDoc(path, base string) (int, []string) {
	score := 0
	var reasons []string
	add := func(points int, why string) {
		score += points
		reasons = append(reasons, why)
	}
	dir := ""
	if i := strings.Index(path, "/"); i >= 0 {
		dir = path[:i]
	}
	switch dir {
	case "plans":
		add(50, "under plans/")
	case "docs":
		add(30, "under docs/")
	case "doc", "documentation":
		add(20, "under "+dir+"/")
	default:
		if !strings.Contains(path, "/") {
			add(5, "repo root")
		}
	}
	if strings.HasPrefix(base, "roadmap") {
		add(25, "primary roadmap name")
	}
	for _, kw := range []struct {
		word   string
		points int
	}{
		{"roadmap", 15}, {"plan", 10}, {"spec", 8}, {"architecture", 8},
		{"adr", 8}, {"prompt", 5}, {"decision", 5}, {"design", 5},
	} {
		if strings.Contains(base, kw.word) {
			add(kw.points, "name matches "+kw.word)
		}
	}
	if score > 100 {
		score = 100
	}
	return score, reasons
}

var sanitizeRe = regexp.MustCompile(`[^a-z0-9]+`)

func sanitize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = sanitizeRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
