package service

import (
	"sort"
	"time"
	"unicode/utf8"

	"github.com/PithomLabs/tracker/internal/domain"
)

// BaselineInfo summarizes one baseline version.
type BaselineInfo struct {
	Version   string    `json:"version"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Items     int       `json:"items"`
	Sources   int       `json:"sources"`
}

// ListBaselines summarizes a project's baselines, newest first.
func (s *Service) ListBaselines(project string) ([]BaselineInfo, error) {
	names, err := s.Store.List("plans/baselines/"+project, ".json")
	if err != nil {
		return nil, err
	}
	var out []BaselineInfo
	for _, n := range names {
		var base domain.RoadmapBaseline
		if err := s.Store.ReadJSON("plans/baselines/"+project+"/"+n, &base); err != nil {
			continue
		}
		// Manifests are immutable; live status comes from the ledger
		// projection (latest decision wins), same as GetBaseline.
		status, _, err := s.baselineDecision(project, base.Version)
		if err != nil {
			return nil, err
		}
		out = append(out, BaselineInfo{Version: base.Version, Status: status,
			CreatedAt: base.CreatedAt, Items: len(base.Items), Sources: len(base.Sources)})
	}
	sort.Slice(out, func(i, j int) bool { return vnum(out[i].Version) > vnum(out[j].Version) })
	return out, nil
}

// ActivityReport is one report summarized for the dashboard.
type ActivityReport struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Body      string    `json:"body,omitempty"`
	Files     []string  `json:"files,omitempty"`
	TestExit  *int      `json:"test_exit,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// SessionActivity is one session with its reports.
type SessionActivity struct {
	Session domain.Session   `json:"session"`
	Reports []ActivityReport `json:"reports"`
}

// Activity lists a project's sessions (newest first) with report summaries.
// Empty project lists every session.
func (s *Service) Activity(project string) ([]SessionActivity, error) {
	projects := []string{project}
	if project == "" {
		all, err := s.Projects()
		if err != nil {
			return nil, err
		}
		projects = nil
		for _, p := range all {
			projects = append(projects, p.Name)
		}
	}
	var out []SessionActivity
	for _, proj := range projects {
		sessions, err := s.allSessions(proj)
		if err != nil {
			return nil, err
		}
		for i := range sessions {
			ses := sessions[i]
			reps, err := s.Reports(ses.Project, ses.ID)
			if err != nil {
				return nil, err
			}
			sa := SessionActivity{Session: ses}
			for _, r := range reps {
				ar := ActivityReport{ID: r.ID, Kind: r.Kind, Body: snippet(r.Body, 300), Files: r.Files, CreatedAt: r.CreatedAt}
				if r.Test != nil {
					e := r.Test.ExitCode
					ar.TestExit = &e
				}
				sa.Reports = append(sa.Reports, ar)
			}
			out = append(out, sa)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Session.CreatedAt.After(out[j].Session.CreatedAt) })
	return out, nil
}

// PromptMeta summarizes one persisted prompt.
type PromptMeta struct {
	ID        string    `json:"id"`
	Project   string    `json:"project"`
	Task      string    `json:"task"`
	CreatedAt time.Time `json:"created_at"`
	SHA256    string    `json:"sha256"`
	Policy    string    `json:"policy"`
	Roadmap   string    `json:"roadmap"`
}

// ListPrompts summarizes persisted prompts, newest first.
func (s *Service) ListPrompts() ([]PromptMeta, error) {
	names, err := s.Store.List("plans/prompts", ".json")
	if err != nil {
		return nil, err
	}
	var out []PromptMeta
	for _, n := range names {
		var rec domain.PromptRecord
		if err := s.Store.ReadJSON("plans/prompts/"+n, &rec); err != nil {
			continue
		}
		out = append(out, PromptMeta{ID: rec.ID, Project: rec.Project, Task: rec.Task,
			CreatedAt: rec.CreatedAt, SHA256: rec.SHA256, Policy: rec.Policy, Roadmap: rec.RoadmapBase})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func snippet(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}
