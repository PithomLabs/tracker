// Package reconcile deterministically maps approved intent, reported work,
// and observed evidence to per-item statuses. Rules are documented in
// D-impl-08; unmapped observed code is flagged for review, never auto-labeled.
package reconcile

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
)

// Inputs is everything one reconcile pass consults.
type Inputs struct {
	Items      []domain.RoadmapItem
	BaselineAt time.Time
	Reports    map[string][]domain.Report // keyed by task ID
	Changed    []string                   // observed "repo:path" files
	Accepted   map[string]time.Time       // task ID -> owner acceptance time
	Now        time.Time
	// Stale marks reports submitted under superseded context. Stale
	// reports stay visible as evidence but never advance status.
	Stale map[string]bool // report ID -> stale
	// Decided marks scope reports with an owner decision (accept,
	// reject, or defer). Decided proposals stay visible as evidence
	// but no longer force deviation-review: the question is settled.
	Decided map[string]bool // scope report ID -> decided
	// Independent carries Tracker-executed validations attributed to
	// tasks (keyed by task ID, expanded from approved coverage). Only
	// these — never agent test claims — can satisfy verification.
	Independent map[string][]domain.IndependentResult
	// CurrentDigest is the worktree digest of the assessed state. A
	// passing independent run verifies only when its digest matches:
	// passes against stale or unrelated states never verify.
	CurrentDigest string
}

// Bundle is the self-contained input for remote/bundled assessment
// (Sprite tool): same types, supplied explicitly, no local access.
type Bundle struct {
	Items   []domain.RoadmapItem       `json:"items"`
	Reports map[string][]domain.Report `json:"reports"`
	Changed []string                   `json:"changed"`
}

// ValidateBundle enforces the data-only boundary: no absolute local paths,
// no parent traversal, bounded sizes. Anything crossing into local-FS
// references is refused before assessment.
func ValidateBundle(b Bundle) error {
	if len(b.Items) == 0 {
		return fmt.Errorf("bundle: no items")
	}
	if len(b.Items) > 5000 {
		return fmt.Errorf("bundle: too many items")
	}
	bad := func(s string) bool {
		return strings.Contains(s, "..") || strings.HasPrefix(s, "/") ||
			strings.HasPrefix(s, "C:") || strings.Contains(s, ":/home/") ||
			strings.Contains(s, ":/tmp/")
	}
	for _, it := range b.Items {
		for _, s := range []string{it.Title, it.Scope, it.SourceRef} {
			if bad(s) {
				return fmt.Errorf("bundle: item %s references local filesystem", it.ID)
			}
		}
		for _, c := range it.Criteria {
			if bad(c) {
				return fmt.Errorf("bundle: item %s criteria reference local filesystem", it.ID)
			}
		}
	}
	for _, reps := range b.Reports {
		for _, r := range reps {
			if bad(r.Body) {
				return fmt.Errorf("bundle: report %s references local filesystem", r.ID)
			}
		}
	}
	return nil
}

// ReconcileBundle assesses a supplied bundle with no local reads.
func ReconcileBundle(b Bundle, now time.Time) []domain.ItemAssessment {
	return Reconcile(Inputs{Items: b.Items, Reports: b.Reports, Changed: b.Changed, Now: now})
}

// Reconcile computes one verdict per item.
func Reconcile(in Inputs) []domain.ItemAssessment {
	out := make([]domain.ItemAssessment, 0, len(in.Items))
	for _, it := range in.Items {
		out = append(out, verdict(it, in))
	}
	return out
}

func verdict(it domain.RoadmapItem, in Inputs) domain.ItemAssessment {
	v := domain.ItemAssessment{ItemID: it.ID, Status: domain.StatusNotStarted}
	planned := in.BaselineAt
	if !planned.IsZero() {
		v.PlannedAt = &planned
	}
	reps := in.Reports[it.ID]
	var (
		hasPlan, hasProgress, hasFiles, hasCompletion bool
		passingTests, failingTests                    int
		blockers, proposals                           []string
	)
	for _, r := range reps {
		if in.Stale[r.ID] {
			v.Stale = append(v.Stale, r.ID)
			v.Evidence = append(v.Evidence, "report:"+r.ID)
			continue
		}
		switch r.Kind {
		case domain.ReportPlan:
			hasPlan = true
		case domain.ReportProgress, domain.ReportFindings:
			hasProgress = true
		case domain.ReportFiles:
			hasFiles = true
		case domain.ReportTests:
			if r.Test != nil && r.Test.ExitCode == 0 {
				passingTests++
			} else {
				failingTests++
			}
		case domain.ReportBlockers:
			blockers = append(blockers, r.Body)
		case domain.ReportScope:
			if !in.Decided[r.ID] {
				proposals = append(proposals, r.Body)
			}
		case domain.ReportCompletion:
			hasCompletion = true
		}
		v.Evidence = append(v.Evidence, "report:"+r.ID)
	}
	for _, r := range reps {
		if r.Kind != domain.ReportFiles {
			continue
		}
		for _, f := range r.Files {
			for _, c := range in.Changed {
				if claims(c, f) {
					v.Evidence = append(v.Evidence, "observed:"+c)
				}
			}
		}
	}
	switch {
	case len(proposals) > 0:
		v.Status = domain.StatusDeviationReview
		v.Gaps = []string{"scope proposal pending owner review"}
		v.Note = joinBodies(proposals)
	case len(blockers) > 0:
		v.Status = domain.StatusBlocked
		v.Gaps = []string{"open blockers reported"}
		v.Note = joinBodies(blockers)
	case independentPass(in, it.ID) && (hasFiles || hasCompletion) && !independentFail(in, it.ID):
		v.Status = domain.StatusVerified
		t := latestIndependentTime(in, it.ID)
		v.VerifiedAt = &t
		if ft := firstTime(reps, domain.ReportFiles, domain.ReportCompletion); !ft.IsZero() {
			v.ImplAt = &ft
		}
	case hasFiles || hasCompletion:
		v.Status = domain.StatusImplementedUnverified
		if ft := firstTime(reps, domain.ReportFiles, domain.ReportCompletion); !ft.IsZero() {
			v.ImplAt = &ft
		}
		covering := in.Independent[it.ID]
		if len(covering) == 0 {
			v.Gaps = append(v.Gaps, "no Tracker validation covers this task")
		} else if independentFail(in, it.ID) {
			v.Gaps = append(v.Gaps, "independent validation failed: "+independentFailNames(in, it.ID))
		} else {
			v.Gaps = append(v.Gaps, "no passing Tracker validation on current worktree state")
		}
		if passingTests > 0 {
			v.Gaps = append(v.Gaps, "agent test claims are not independent evidence")
		}
		if failingTests > 0 {
			v.Gaps = append(v.Gaps, "agent-reported test failures present")
		}
		if hasCompletion {
			v.Gaps = append(v.Gaps, "completion claim not independently verified")
		}
	case hasPlan || hasProgress:
		v.Status = domain.StatusInProgress
	default:
		v.Gaps = []string{"no implementation demonstrated"}
	}
	if at, ok := in.Accepted[it.ID]; ok {
		v.AcceptedAt = &at
	}
	if len(v.Stale) > 0 {
		sort.Strings(v.Stale)
		v.Gaps = append(v.Gaps, fmt.Sprintf("%d report(s) predate a governance amendment; reconcile and re-report", len(v.Stale)))
	}
	sort.Strings(v.Evidence)
	return v
}

// independentPass reports whether at least one covering independent run
// passed against the current assessed state. Agent claims never count.
func independentPass(in Inputs, task string) bool {
	for _, r := range in.Independent[task] {
		if r.ExitCode == 0 && r.Digest != "" && in.CurrentDigest != "" && r.Digest == in.CurrentDigest {
			return true
		}
	}
	return false
}

// independentFail reports whether any covering independent run failed.
// Failures block regardless of digest: a failing validation must be
// re-run to passing before the task can verify.
func independentFail(in Inputs, task string) bool {
	for _, r := range in.Independent[task] {
		if r.ExitCode != 0 {
			return true
		}
	}
	return false
}

func independentFailNames(in Inputs, task string) string {
	var names []string
	for _, r := range in.Independent[task] {
		if r.ExitCode != 0 {
			name := r.Name
			if name == "" {
				name = strings.Join(r.Command, " ")
			}
			names = append(names, fmt.Sprintf("%s (exit %d)", name, r.ExitCode))
		}
	}
	sort.Strings(names)
	return strings.Join(names, "; ")
}

func latestIndependentTime(in Inputs, task string) time.Time {
	var latest time.Time
	for _, r := range in.Independent[task] {
		if r.ExitCode == 0 && r.At.After(latest) {
			latest = r.At
		}
	}
	return latest
}

// Unmapped returns observed changed files no put-files report claims.
func Unmapped(changed []string, reports map[string][]domain.Report) []string {
	claimed := map[string]bool{}
	for _, reps := range reports {
		for _, r := range reps {
			if r.Kind != domain.ReportFiles {
				continue
			}
			for _, f := range r.Files {
				for _, c := range changed {
					if claims(c, f) {
						claimed[c] = true
					}
				}
			}
		}
	}
	var out []string
	for _, c := range changed {
		if !claimed[c] {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

// claims reports whether a "repo:path" changed entry is claimed by a
// reported file path (exact or suffix match on the path part).
func claims(changed, file string) bool {
	if i := strings.Index(changed, ":"); i >= 0 {
		changed = changed[i+1:]
	}
	return changed == file || strings.HasSuffix(changed, "/"+file)
}

func joinBodies(bodies []string) string {
	if len(bodies) == 1 {
		return bodies[0]
	}
	return strings.Join(bodies, " | ")
}

func firstTime(reps []domain.Report, kinds ...string) time.Time {
	want := map[string]bool{}
	for _, k := range kinds {
		want[k] = true
	}
	var first time.Time
	for _, r := range reps {
		if !want[r.Kind] {
			continue
		}
		if first.IsZero() || r.CreatedAt.Before(first) {
			first = r.CreatedAt
		}
	}
	return first
}

func latestTestTime(reps []domain.Report) time.Time {
	var last time.Time
	for _, r := range reps {
		if r.Kind != domain.ReportTests || r.Test == nil || r.Test.ExitCode != 0 {
			continue
		}
		if last.IsZero() || r.CreatedAt.After(last) {
			last = r.CreatedAt
		}
	}
	if last.IsZero() {
		last = time.Now().UTC()
	}
	return last
}
