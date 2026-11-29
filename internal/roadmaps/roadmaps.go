// Package roadmaps harvests project planning documents into generic,
// traceable roadmap graphs. Interpretation is deterministic and generic:
// no project taxonomy is hardcoded. Agent-assisted refinement can amend
// baselines later; every item keeps its source reference either way.
package roadmaps

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/depgraph"
	"github.com/PithomLabs/tracker/internal/domain"
)

var (
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
	bulletRe   = regexp.MustCompile(`^\s*[-*]\s+(.+?)\s*$`)
	aliasRe    = regexp.MustCompile(`^[A-Za-z]*\d[\w.\-]*$`)
	criteriaRe = regexp.MustCompile(`(?i)criteria|acceptance|accept\b|requires?\b|must\b|exit\b|definition of done`)
	dependsRe  = regexp.MustCompile(`(?i)(?:depends?\s+on|blocked\s+by|requires?|needs?)\s*[:\-]?\s*(.+)`)
	tokenSplit = regexp.MustCompile(`[\s,;()\[\]{}"']+`)
	roleRe     = regexp.MustCompile(`(?i)^role\s*:\s*(\S+)\s*$`)
	fenceRe    = regexp.MustCompile("^\\s*```")
)

// Harvest reads a project's roadmap sources and builds an unsaved draft
// baseline. Sources are repo-relative paths (or repo:path); reads never
// escape the repo.
func Harvest(p *domain.Project, states []domain.RepoState) (*domain.RoadmapBaseline, error) {
	byName := map[string]domain.RepoRef{}
	for _, r := range p.Repos {
		byName[r.Name] = r
	}
	base := &domain.RoadmapBaseline{
		Project:   p.Name,
		Status:    domain.BaselineProposed,
		CreatedAt: time.Now().UTC(),
		Repos:     states,
	}
	seq := 0
	nextID := func() string {
		seq++
		return fmt.Sprintf("TRK-%s-%04d", strings.ToUpper(p.Name), seq)
	}
	for _, src := range p.RoadmapSources {
		repo, rel, prefixed := splitSource(src.Path)
		var ref domain.RepoRef
		if !prefixed {
			// Single-repo projects may omit the repo prefix.
			if len(p.Repos) == 1 {
				ref, rel = p.Repos[0], src.Path
			} else {
				return nil, fmt.Errorf("roadmap source %q: use repo:path form", src.Path)
			}
		} else {
			var ok bool
			ref, ok = byName[repo]
			if !ok {
				return nil, fmt.Errorf("roadmap source %q: unknown repo %q", src.Path, repo)
			}
		}
		abs := filepath.Join(ref.Path, filepath.FromSlash(rel))
		if !strings.HasPrefix(filepath.Clean(abs), filepath.Clean(ref.Path)) {
			return nil, fmt.Errorf("roadmap source %q escapes repo", src.Path)
		}
		raw, err := os.ReadFile(abs)
		if err != nil {
			return nil, fmt.Errorf("roadmap source %s: %w", src.Path, err)
		}
		sum := sha256.Sum256(raw)
		base.Sources = append(base.Sources, domain.SourceDoc{
			Path:   ref.Name + ":" + rel,
			SHA256: "sha256:" + hex.EncodeToString(sum[:]),
		})
		items, warns, err := interpretMarkdown(nextID, ref.Name+":"+rel, string(raw))
		if err != nil {
			return nil, err
		}
		base.Items = append(base.Items, items...)
		base.Warnings = append(base.Warnings, warns...)
	}
	depWarns, err := resolveDepends(base.Items)
	if err != nil {
		return nil, err
	}
	base.Warnings = append(base.Warnings, depWarns...)
	return base, nil
}

// splitSource splits "repo:path"; prefixed is false for bare paths.
func splitSource(s string) (repo, rel string, prefixed bool) {
	if i := strings.Index(s, ":"); i > 0 {
		return s[:i], s[i+1:], true
	}
	return "", s, false
}

type heading struct {
	level int
	title string
	line  int
	body  []string
}

func interpretMarkdown(nextID func() string, ref, body string) ([]domain.RoadmapItem, []string, error) {
	lines := strings.Split(body, "\n")
	var heads []heading
	var cur *heading
	inFence := false
	flush := func() {
		if cur != nil {
			heads = append(heads, *cur)
			cur = nil
		}
	}
	for i, ln := range lines {
		if fenceRe.MatchString(ln) {
			inFence = !inFence
		}
		if !inFence {
			if m := headingRe.FindStringSubmatch(ln); m != nil {
				flush()
				cur = &heading{level: len(m[1]), title: strings.TrimSpace(m[2]), line: i + 1}
				continue
			}
		}
		if cur != nil {
			cur.body = append(cur.body, ln)
		}
	}
	flush()
	items := make([]domain.RoadmapItem, 0, len(heads))
	var warns []string
	warn := func(format string, args ...any) {
		if len(warns) < 20 {
			warns = append(warns, fmt.Sprintf(format, args...))
		}
	}
	var stack []int // indexes into items by open level
	for _, h := range heads {
		it := domain.RoadmapItem{
			ID:        nextID(),
			Title:     h.title,
			Kind:      "section",
			SourceRef: fmt.Sprintf("%s#L%d", ref, h.line),
			Aliases:   aliasesIn(h.title),
		}
		scope, criteria, role, err := sectionBody(h.body)
		if err != nil {
			return nil, nil, fmt.Errorf("%s#L%d %q: %w", ref, h.line, h.title, err)
		}
		it.Scope, it.Criteria = scope, criteria
		if role == "" {
			role = domain.RoleSection
			if len(criteria) > 0 {
				warn("unmarked heading %q carries acceptance criteria; add `- Role: task` or move them", h.title)
			}
		}
		it.Role = role
		for len(stack) > 0 && levelOf(items, stack[len(stack)-1]) >= h.level {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			parent := &items[stack[len(stack)-1]]
			it.ParentID = parent.ID
			parent.Children = append(parent.Children, it.ID)
		}
		items = append(items, it)
		stack = append(stack, len(items)-1)
	}
	return items, warns, nil
}

func levelOf(items []domain.RoadmapItem, idx int) int {
	// Level is recoverable from tree depth; recompute cheaply.
	depth := 1
	for id := items[idx].ParentID; id != ""; {
		depth++
		found := false
		for i := range items {
			if items[i].ID == id {
				id = items[i].ParentID
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return depth
}

func aliasesIn(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, tok := range tokenSplit.Split(s, -1) {
		tok = strings.Trim(tok, ".-–—")
		if len(tok) < 2 || len(tok) > 24 || !aliasRe.MatchString(tok) {
			continue
		}
		if !seen[tok] {
			seen[tok] = true
			out = append(out, tok)
		}
	}
	sort.Strings(out)
	return out
}

func sectionBody(lines []string) (scope string, criteria []string, role string, err error) {
	var paras []string
	var cur []string
	roleSet := false
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, strings.Join(cur, " "))
			cur = nil
		}
	}
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			flush()
			continue
		}
		if m := bulletRe.FindStringSubmatch(ln); m != nil {
			flush()
			if rm := roleRe.FindStringSubmatch(m[1]); rm != nil {
				if roleSet {
					return "", nil, "", fmt.Errorf("duplicate Role marker: %q", m[1])
				}
				roleSet = true
				switch strings.ToLower(rm[1]) {
				case domain.RoleTask, domain.RoleSection:
					role = strings.ToLower(rm[1])
				default:
					return "", nil, "", fmt.Errorf("unknown Role %q (want task|section)", rm[1])
				}
				continue
			}
			if criteriaRe.MatchString(m[1]) && len(criteria) < 20 {
				criteria = append(criteria, strings.TrimSpace(m[1]))
			}
			continue
		}
		if strings.HasPrefix(t, "|") || strings.HasPrefix(t, "#") {
			continue
		}
		cur = append(cur, t)
	}
	flush()
	if len(paras) > 0 {
		scope = paras[0]
		if len(scope) > 2000 {
			scope = scope[:2000] + "…"
		}
	}
	return scope, criteria, role, nil
}

// resolveDepends links "depends on X / blocked by Y" bullets to item aliases.
// Unresolvable mentions are reported as warnings, never invented.
// Edges resolving to structural-only nodes are hard errors: dependencies
// target actionable work, never organizational headings.
func resolveDepends(items []domain.RoadmapItem) ([]string, error) {
	var warnings []string
	warn := func(format string, args ...any) {
		if len(warnings) < 20 {
			warnings = append(warnings, fmt.Sprintf(format, args...))
		}
	}
	byAlias := map[string]string{}
	roleByID := map[string]string{}
	for i := range items {
		for _, a := range items[i].Aliases {
			if _, ok := byAlias[a]; !ok {
				byAlias[a] = items[i].ID
			}
		}
		byAlias[items[i].ID] = items[i].ID
		roleByID[items[i].ID] = items[i].Role
	}
	for i := range items {
		for _, c := range items[i].Criteria {
			m := dependsRe.FindStringSubmatch(c)
			if m == nil {
				continue
			}
			for _, tok := range tokenSplit.Split(m[1], -1) {
				tok = strings.Trim(tok, ".-")
				if id, ok := byAlias[tok]; ok && id != items[i].ID {
					if roleByID[id] == domain.RoleSection {
						return nil, fmt.Errorf("%s: dependency %q targets structural-only node %s", items[i].ID, tok, id)
					}
					items[i].DependsOn = append(items[i].DependsOn, id)
				} else if ok && id == items[i].ID {
					warn("%s: self-mention %q ignored", items[i].ID, tok)
				} else if looksLikeRef(tok) {
					warn("%s: unresolvable reference %q ignored", items[i].ID, tok)
				}
			}
		}
		items[i].DependsOn = dedupe(items[i].DependsOn)
	}
	if cycle := depgraph.FindCycle(items); cycle != nil {
		warn("dependency cycle preserved verbatim: %s (amend to resolve)", strings.Join(cycle, " -> "))
	}
	return warnings, nil
}

// looksLikeRef reports whether a token resembles an ID reference rather
// than prose (contains a digit and is short, uppercase, or dotted).
func looksLikeRef(tok string) bool {
	if len(tok) < 2 || len(tok) > 24 || strings.Contains(tok, " ") {
		return false
	}
	hasDigit := false
	for _, c := range tok {
		if c >= '0' && c <= '9' {
			hasDigit = true
		}
	}
	return hasDigit
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
