package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/exec"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/reconcile"
)

// latestAssessmentName returns the most recently created assessment file.
// Order is (CreatedAt, name): assessment IDs carry only second precision
// plus a random suffix, so same-second runs would otherwise order randomly
// and a stale assessment could pose as latest.
func (s *Service) latestAssessmentName(project string) (string, error) {
	names, err := s.Store.List("plans/assessments/"+project, ".json")
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", fmt.Errorf("project %s: no assessments yet", project)
	}
	best, bestAt := names[0], time.Time{}
	for _, n := range names {
		var a domain.Assessment
		at := time.Time{}
		if err := s.Store.ReadJSON("plans/assessments/"+project+"/"+n, &a); err == nil {
			at = a.CreatedAt
		}
		if at.After(bestAt) || (at.Equal(bestAt) && n > best) {
			best, bestAt = n, at
		}
	}
	return best, nil
}

// GetAssessment returns the latest persisted assessment for a project,
// optionally narrowed to one task's item verdicts.
func (s *Service) GetAssessment(project, task string) (*domain.Assessment, error) {
	name, err := s.latestAssessmentName(project)
	if err != nil {
		return nil, err
	}
	var full domain.Assessment
	if err := s.Store.ReadJSON("plans/assessments/"+project+"/"+name, &full); err != nil {
		return nil, err
	}
	if task == "" {
		return &full, nil
	}
	narrow := full
	narrow.Items = nil
	for _, it := range full.Items {
		if it.ItemID == task {
			narrow.Items = append(narrow.Items, it)
		}
	}
	if len(narrow.Items) == 0 {
		return nil, fmt.Errorf("project %s: no verdict for task %s", project, task)
	}
	return &narrow, nil
}

// Assess collects fresh evidence, runs authorized test commands, reconciles
// every baseline item, persists the assessment, and returns it.
func (s *Service) Assess(project string) (*domain.Assessment, error) {
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return nil, fmt.Errorf("assess %s: no approved baseline: %w", project, err)
	}
	now := time.Now().UTC()
	evidence, err := s.Evidence(project)
	if err != nil {
		return nil, err
	}
	var changed []string
	for _, e := range evidence {
		if e.Kind == "changed-file" {
			changed = append(changed, e.Repo+":"+e.Ref)
		}
	}
	// Authorized test commands run here; failures to execute are evidence,
	// not fatal (a failing command yields no passing evidence either way).
	// Records feed reconciliation as the ONLY verification-capable test
	// input; agent claims never verify (F-02).
	var recs []domain.ExecRecord
	if rs, err := s.RunTestCommands(project); err != nil {
		evidence = append(evidence, domain.EvidenceItem{Kind: "test-error", Observed: now, Detail: err.Error()})
	} else {
		recs = rs
		for _, rec := range recs {
			evidence = append(evidence, domain.EvidenceItem{
				Kind: "test-run", Ref: strings.Join(rec.Command, " "),
				Observed: now, Detail: fmt.Sprintf("exit=%d truncated=%v isolated=%v source_changed=%v",
					rec.ExitCode, rec.Truncated, rec.Isolated, rec.SourceChanged),
				Exec: &rec,
			})
		}
	}
	reports := map[string][]domain.Report{}
	sessions, err := s.allSessions(project)
	if err != nil {
		return nil, err
	}
	for i := range sessions {
		reps, err := s.Reports(project, sessions[i].ID)
		if err != nil {
			return nil, err
		}
		reports[sessions[i].Task] = append(reports[sessions[i].Task], reps...)
	}
	accepted, err := s.acceptances(project)
	if err != nil {
		return nil, err
	}
	stale, err := s.staleReports(project, reports)
	if err != nil {
		return nil, err
	}
	decided, err := s.decidedProposals(project)
	if err != nil {
		return nil, err
	}
	independent, currentDigest := s.attributeIndependent(project, base, recs)
	if currentDigest == "" && len(recs) > 0 {
		evidence = append(evidence, domain.EvidenceItem{Kind: "digest-error",
			Observed: now, Detail: "worktree digest unavailable; independent runs cannot verify this assessment"})
	}
	items := reconcile.Reconcile(reconcile.Inputs{
		Items: actionableItems(base.Items), BaselineAt: base.CreatedAt,
		Reports: reports, Changed: changed, Accepted: accepted, Now: now,
		Stale: stale, Decided: decided,
		Independent: independent, CurrentDigest: currentDigest,
	})
	tok := make([]byte, 4)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	a := &domain.Assessment{
		ID:      "asm-" + project + "-" + now.Format("20060102-150405") + "-" + hex.EncodeToString(tok),
		Project: project, Baseline: base.Version, CreatedAt: now,
		Items: items, Unmapped: reconcile.Unmapped(changed, reports), Evidence: evidence,
	}
	rel := "plans/assessments/" + project + "/" + a.ID + ".json"
	if err := s.Store.WriteJSON(rel, a); err != nil {
		return nil, err
	}
	if err := s.emitAssessment(project, a, evidence); err != nil {
		return nil, err
	}
	return a, nil
}

// attributeIndependent expands this assessment's Tracker-executed runs to
// per-task results using the APPROVED baseline's validation coverage, and
// digests the current source worktree those runs must match. Runs whose
// command has no coverage entry attribute to nothing and verify nothing.
// "*" covers every baseline task explicitly. Unknown task
// IDs in coverage match nothing (amend-time validation rejects them, so
// reaching here means data corruption — fail closed by non-match).
func (s *Service) attributeIndependent(project string, base *domain.RoadmapBaseline, recs []domain.ExecRecord) (map[string][]domain.IndependentResult, string) {
	out := map[string][]domain.IndependentResult{}
	known := map[string]bool{}
	for i := range base.Items {
		known[base.Items[i].ID] = true
	}
	for _, rec := range recs {
		tasks, ok := base.ValidationCoverage[rec.Name]
		if !ok {
			continue
		}
		var ids []string
		for _, t := range tasks {
			if t == "*" {
				for i := range base.Items {
					ids = append(ids, base.Items[i].ID)
				}
				break
			}
			if known[t] {
				ids = append(ids, t)
			}
		}
		for _, id := range ids {
			out[id] = append(out[id], domain.IndependentResult{
				Project: project, Task: id, Name: rec.Name,
				Command: rec.Command, ExitCode: rec.ExitCode,
				At: rec.StartedAt, Digest: rec.WorktreeDigest,
				Heads: rec.Heads, Executor: rec.Executor,
			})
		}
	}
	p, err := s.GetProject(project)
	if err != nil || len(p.Repos) == 0 {
		return out, ""
	}
	digest, err := exec.DigestWorktree(p.Repos[0].Path)
	if err != nil {
		return out, ""
	}
	return out, digest
}

// emitAssessment records observations, test runs, deviations, and the
// assessment itself as events. Content lives in the file; the ledger
// records that it happened, with digests.
func (s *Service) emitAssessment(project string, a *domain.Assessment, evidence []domain.EvidenceItem) error {
	l, err := s.ledgerFor(project)
	if err != nil {
		return err
	}
	for _, e := range evidence {
		switch e.Kind {
		case "git-state":
			parts := strings.SplitN(e.Ref, "@", 2)
			branch, head := "", ""
			if len(parts) == 2 {
				branch, head = parts[0], parts[1]
			}
			if _, _, err := emit(l, ledger.Input{
				ProjectID: project, EventType: ledger.ObservationRecorded, Actor: ledger.ActorTracker,
				Payload: ledger.ObservationRecordedPayload{Repo: e.Repo, Branch: branch, HEAD: head, Clean: strings.Contains(e.Detail, "clean=true")},
			}); err != nil {
				return err
			}
		case "test-run":
			if e.Exec == nil {
				continue
			}
			ex := e.Exec
			if _, _, err := emit(l, ledger.Input{
				ProjectID: project, EventType: ledger.TestExecutionRecorded, Actor: ledger.ActorTracker,
				Payload: ledger.TestExecutionRecordedPayload{
					Command: ex.Command, Workdir: ex.Workdir, BinaryHash: ex.BinaryHash,
					ExitCode: ex.ExitCode, OutputSHA: ex.OutputSHA, Output: ex.Output,
					Truncated: ex.Truncated, Isolated: ex.Isolated, Source: ex.Source, SourceChanged: ex.SourceChanged,
				},
			}); err != nil {
				return err
			}
		}
	}
	for i := range a.Items {
		it := &a.Items[i]
		if it.Status != domain.StatusBlocked && it.Status != domain.StatusDeviationReview {
			continue
		}
		if _, _, err := emit(l, ledger.Input{
			ProjectID: project, EventType: ledger.DeviationIdentified, Actor: ledger.ActorTracker,
			TaskID:  it.ItemID,
			Payload: ledger.DeviationIdentifiedPayload{Task: it.ItemID, Detail: strings.Join(it.Gaps, "; ")},
		}); err != nil {
			return err
		}
	}
	if len(a.Unmapped) > 0 {
		if _, _, err := emit(l, ledger.Input{
			ProjectID: project, EventType: ledger.DeviationIdentified, Actor: ledger.ActorTracker,
			Payload: ledger.DeviationIdentifiedPayload{Task: "", Detail: fmt.Sprintf("%d unmapped paths (see %s)", len(a.Unmapped), a.ID)},
		}); err != nil {
			return err
		}
	}
	raw, err := s.Store.ReadFile("plans/assessments/" + project + "/" + a.ID + ".json")
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	counts := map[string]int{}
	for i := range a.Items {
		counts[a.Items[i].Status]++
	}
	var sc []ledger.StatusCount
	for st, n := range counts {
		sc = append(sc, ledger.StatusCount{Status: st, Count: n})
	}
	sort.Slice(sc, func(i, j int) bool { return sc[i].Status < sc[j].Status })
	_, _, err = emit(l, ledger.Input{
		ProjectID: project, EventType: ledger.AssessmentCreated, Actor: ledger.ActorTracker,
		Payload: ledger.AssessmentCreatedPayload{Assessment: a.ID, Baseline: a.Baseline, Counts: sc, Digest: "sha256:" + hex.EncodeToString(sum[:])},
	})
	return err
}

// AcceptItem records an owner acceptance as an event (the only path to
// accepted_at; agents cannot self-accept). Repeat acceptances are
// separate records; latest wins in projection.
func (s *Service) AcceptItem(project, task, note string, auth ownerauth.Grant) error {
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "accept-item", project, task, note)); err != nil {
		return err
	}
	base, err := s.LatestBaseline(project, true)
	if err != nil {
		return err
	}
	var item *domain.RoadmapItem
	for i := range base.Items {
		if base.Items[i].ID == task {
			item = &base.Items[i]
			break
		}
	}
	if item == nil {
		return fmt.Errorf("unknown task %s", task)
	}
	if !item.Actionable() {
		return fmt.Errorf("task %s is structural, not actionable work", task)
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return err
	}
	_, err = l.Append(ledger.Input{
		ProjectID: project, EventType: ledger.WorkAccepted, Actor: ledger.ActorOwner,
		TaskID: task, Payload: ledger.WorkAcceptedPayload{Task: task, By: ledger.ActorOwner, Note: note},
	})
	return err
}

func (s *Service) acceptances(project string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	events, err := l.Read()
	if err != nil {
		return nil, err
	}
	for i := range events {
		if events[i].EventType != ledger.WorkAccepted {
			continue
		}
		var p ledger.WorkAcceptedPayload
		if jsonUnmarshal(events[i].Payload, &p) != nil {
			continue
		}
		t, _ := time.Parse(time.RFC3339Nano, events[i].RecordedAt)
		out[p.Task] = t
	}
	return out, nil
}
