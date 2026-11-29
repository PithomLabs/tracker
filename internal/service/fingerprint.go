package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
)

// fpDep is one dependency's fingerprinted content.
type fpDep struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Criteria []string `json:"criteria,omitempty"`
}

// fpInputs is the canonical fingerprint input. Field order is pinned;
// slices that are order-free are sorted before hashing. Repo states and
// the baseline version label are DELIBERATELY excluded: only content
// (task, criteria, deps, taxonomy, policy, applied decisions) counts, so
// source movement and unrelated amendments never stale a task.
type fpInputs struct {
	Task        string   `json:"task"`
	Title       string   `json:"title"`
	Scope       string   `json:"scope,omitempty"`
	Kind        string   `json:"kind"`
	Criteria    []string `json:"criteria,omitempty"`
	Deps        []fpDep  `json:"deps,omitempty"`
	Taxonomy    string   `json:"taxonomy_version"`
	TaxonomySHA string   `json:"taxonomy_sha256"`
	Policy      string   `json:"policy_version"`
	Decisions   []string `json:"decisions,omitempty"`
	CoverageSHA string   `json:"coverage_sha256"`
}

// fingerprint computes the context fingerprint for a task from current
// authoritative inputs plus the IDs of applied governance decisions.
func (s *Service) fingerprint(project string, item *domain.RoadmapItem, byID map[string]*domain.RoadmapItem, base *domain.RoadmapBaseline, policy string) (string, error) {
	tax, err := s.Taxonomy(project)
	if err != nil {
		return "", err
	}
	taxRaw, err := json.Marshal(tax.Terms)
	if err != nil {
		return "", err
	}
	taxSum := sha256.Sum256(taxRaw)
	cov := map[string][]string{}
	for cmd, tasks := range base.ValidationCoverage {
		for _, t := range tasks {
			if t == "*" || t == item.ID {
				ts := append([]string(nil), tasks...)
				sort.Strings(ts)
				cov[cmd] = ts
				break
			}
		}
	}
	covRaw, err := json.Marshal(cov)
	if err != nil {
		return "", err
	}
	covSum := sha256.Sum256(covRaw)
	closure, err := depClosure(base.Items, item.ID)
	if err != nil {
		return "", err
	}
	var deps []fpDep
	for _, id := range closure {
		d, ok := byID[id]
		if !ok {
			continue
		}
		deps = append(deps, fpDep{ID: d.ID, Title: d.Title, Criteria: d.Criteria})
	}
	sort.Slice(deps, func(i, j int) bool { return deps[i].ID < deps[j].ID })
	decisions, err := s.decisionsFor(project, item.ID, depIDs(deps))
	if err != nil {
		return "", err
	}
	in := fpInputs{
		Task: item.ID, Title: item.Title, Scope: item.Scope, Kind: item.Kind,
		Criteria: item.Criteria, Deps: deps, Taxonomy: tax.Version,
		TaxonomySHA: "sha256:" + hex.EncodeToString(taxSum[:]),
		Policy:      policy, Decisions: decisions,
		CoverageSHA: "sha256:" + hex.EncodeToString(covSum[:]),
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func depIDs(deps []fpDep) []string {
	var out []string
	for _, d := range deps {
		out = append(out, d.ID)
	}
	return out
}

// decisionsFor returns sorted IDs of governance-advancing events applying
// to a task: project-wide ones plus task- and dependency-scoped ones.
func (s *Service) decisionsFor(project, task string, deps []string) ([]string, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	inScope := map[string]bool{task: true}
	for _, d := range deps {
		inScope[d] = true
	}
	var out []string
	for i := range events {
		e := &events[i]
		if !ledger.SignalsStaleness(e.EventType) {
			continue
		}
		if e.TaskID == "" || inScope[e.TaskID] {
			out = append(out, e.EventID)
		}
	}
	sort.Strings(out)
	return out, nil
}

// newSnapshotID returns ctx-<128 bits hex>.
func newSnapshotID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "ctx-" + hex.EncodeToString(b[:]), nil
}
