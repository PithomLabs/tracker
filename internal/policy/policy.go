// Package policy loads versioned permanent policy and assembles
// task-specific dynamic prompts. Assembly is deterministic: identical
// inputs produce identical prompt bytes (timestamps live in metadata,
// never in the body).
package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/PithomLabs/tracker/internal/domain"
)

// Version pins one policy document with its content hash.
type Version struct {
	Name   string
	Text   string
	SHA256 string
}

// Input is everything the assembler consults.
type Input struct {
	Policy    Version
	Project   string
	Item      domain.RoadmapItem
	Depends   []domain.RoadmapItem
	Baseline  string
	Repos     []domain.RepoState
	Sources   []domain.SourceDoc
	Tests     []domain.TestCommand
	Blockers  []string
	Proposals []string
}

// Load reads plans/policy/<version>.md and hashes it.
func Load(read func(rel string) ([]byte, error), version string) (Version, error) {
	raw, err := read("plans/policy/" + version + ".md")
	if err != nil {
		return Version{}, err
	}
	sum := sha256.Sum256(raw)
	return Version{Name: version, Text: string(raw), SHA256: "sha256:" + hex.EncodeToString(sum[:])}, nil
}

// Assemble renders the deterministic prompt body for in.
func Assemble(in Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Task prompt: %s\n\n", in.Item.Title)
	fmt.Fprintf(&b, "Project: %s | Baseline: %s | Policy: %s (%s)\n\n",
		in.Project, in.Baseline, in.Policy.Name, short(in.Policy.SHA256))
	b.WriteString("## Assigned requirement\n\n")
	fmt.Fprintf(&b, "- Item: %s (%s)\n- Kind: %s\n", in.Item.ID, in.Item.Title, in.Item.Kind)
	if len(in.Item.Aliases) > 0 {
		fmt.Fprintf(&b, "- Source IDs: %s\n", strings.Join(in.Item.Aliases, ", "))
	}
	fmt.Fprintf(&b, "- Source: %s\n", in.Item.SourceRef)
	if in.Item.Scope != "" {
		fmt.Fprintf(&b, "\nScope:\n%s\n", in.Item.Scope)
	}
	b.WriteString("\n## Acceptance criteria\n\n")
	if len(in.Item.Criteria) == 0 {
		b.WriteString("- (none recorded — clarify with the owner before implementing)\n")
	}
	for _, c := range in.Item.Criteria {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	b.WriteString("\n## Dependencies\n\n")
	if len(in.Depends) == 0 {
		b.WriteString("- (none recorded)\n")
	}
	deps := append([]domain.RoadmapItem(nil), in.Depends...)
	sort.Slice(deps, func(i, j int) bool { return deps[i].ID < deps[j].ID })
	for _, d := range deps {
		fmt.Fprintf(&b, "- %s: %s (%s)\n", d.ID, d.Title, d.SourceRef)
	}
	b.WriteString("\n## Repository context\n\n")
	repos := append([]domain.RepoState(nil), in.Repos...)
	sort.Slice(repos, func(i, j int) bool { return repos[i].Repo < repos[j].Repo })
	for _, r := range repos {
		clean := "dirty"
		if r.Clean {
			clean = "clean"
		}
		fmt.Fprintf(&b, "- %s: %s branch=%s head=%s %s\n", r.Repo, r.Path, r.Branch, r.HEAD, clean)
	}
	b.WriteString("\n## Roadmap sources\n\n")
	srcs := append([]domain.SourceDoc(nil), in.Sources...)
	sort.Slice(srcs, func(i, j int) bool { return srcs[i].Path < srcs[j].Path })
	for _, s := range srcs {
		fmt.Fprintf(&b, "- %s %s\n", s.Path, s.SHA256)
	}
	b.WriteString("\n## Required verification\n\n")
	if len(in.Tests) == 0 {
		b.WriteString("- (no authorized test commands configured)\n")
	}
	for _, t := range in.Tests {
		fmt.Fprintf(&b, "- %s: %s (workdir: %s)\n", t.Name, strings.Join(t.Argv, " "), t.Workdir)
	}
	if len(in.Blockers) > 0 {
		b.WriteString("\n## Known blockers (resolve or report, do not work around)\n\n")
		for _, bl := range in.Blockers {
			fmt.Fprintf(&b, "- %s\n", bl)
		}
	}
	if len(in.Proposals) > 0 {
		b.WriteString("\n## Open scope proposals (not approved — do not implement)\n\n")
		for _, pr := range in.Proposals {
			fmt.Fprintf(&b, "- %s\n", pr)
		}
	}
	b.WriteString("\n## Scope boundaries (binding)\n\n")
	b.WriteString("- Work ONLY the assigned requirement above.\n")
	b.WriteString("- Do not expand scope, reformat unrelated code, or add features.\n")
	b.WriteString("- Report unexpected findings via findings reports; propose scope changes separately.\n")
	b.WriteString("\n## Permanent policy (verbatim, binding)\n\n")
	b.WriteString(in.Policy.Text)
	if !strings.HasSuffix(in.Policy.Text, "\n") {
		b.WriteString("\n")
	}
	return b.String()
}

// ID derives a stable prompt identifier from the body hash.
func ID(body string) string {
	sum := sha256.Sum256([]byte(body))
	return "prm-" + hex.EncodeToString(sum[:])[:12]
}

// Hash returns the full body digest.
func Hash(body string) string {
	sum := sha256.Sum256([]byte(body))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func short(digest string) string {
	if len(digest) > 19 {
		return digest[:19]
	}
	return digest
}
