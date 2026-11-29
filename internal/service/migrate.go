package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/semantics"
)

// MigrationReport summarizes a dry-run or applied migration.
type MigrationReport struct {
	Projects []ProjectMigration `json:"projects"`
	Events   int                `json:"events"`
	Skipped  int                `json:"skipped_existing"`
	DryRun   bool               `json:"dry_run"`
}

// ProjectMigration counts one project's imported events.
type ProjectMigration struct {
	Project string         `json:"project"`
	Counts  map[string]int `json:"counts"`
}

// MigrateLedger imports legacy plans/ records as genesis events. Originals
// are only read, never moved or rewritten; every event carries its source
// path and digest. Deterministic and idempotent: re-running appends zero
// new events. With dryRun nothing is appended.
func (s *Service) MigrateLedger(dryRun bool, auth ownerauth.Grant) (*MigrationReport, error) {
	rep := &MigrationReport{DryRun: dryRun}
	if !dryRun {
		if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "migrate-ledger", "", "", "")); err != nil {
			return nil, err
		}
	}
	projects, err := s.liveManifests()
	if err != nil {
		return nil, err
	}
	for _, name := range projects {
		pm, added, skipped, err := s.migrateProject(name, dryRun)
		if err != nil {
			return nil, fmt.Errorf("migrate %s: %w", name, err)
		}
		rep.Projects = append(rep.Projects, *pm)
		rep.Events += added
		rep.Skipped += skipped
	}
	return rep, nil
}

func (s *Service) liveManifests() ([]string, error) {
	names, err := s.Store.List("plans/projects", ".json")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		if len(n) > 11 && n[len(n)-11:] == ".draft.json" {
			continue
		}
		out = append(out, n[:len(n)-5])
	}
	sort.Strings(out)
	return out, nil
}

func (s *Service) migrateProject(name string, dryRun bool) (*ProjectMigration, int, int, error) {
	pm := &ProjectMigration{Project: name, Counts: map[string]int{}}
	var l *ledger.Ledger
	if !dryRun {
		var err error
		l, err = s.ledgerFor(name)
		if err != nil {
			return nil, 0, 0, err
		}
	}
	added, skipped := 0, 0
	emitImported := func(in ledger.Input) error {
		in.ProjectID = name
		in.Origin = "imported"
		pm.Counts[string(in.EventType)]++
		if dryRun {
			added++
			return nil
		}
		_, existed, err := emit(l, in)
		if err != nil {
			return err
		}
		if existed {
			skipped++
		} else {
			added++
		}
		return nil
	}

	// Project registration from the live manifest.
	manifestRel := "plans/projects/" + name + ".json"
	manifestRaw, err := s.Store.ReadFile(manifestRel)
	if err != nil {
		return nil, 0, 0, err
	}
	var manifest domain.Project
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		return nil, 0, 0, err
	}
	manifestDigest := digestOf(manifestRaw)
	manifestTime := fileTime(s, manifestRel)
	if err := emitImported(ledger.Input{
		EventID:    ledger.DeterministicID("project", name, manifestRel, manifestDigest),
		SourcePath: manifestRel, SourceSHA256: manifestDigest,
		EventType: ledger.ProjectRegistered, Actor: ledger.ActorOwner, RecordedAt: manifestTime,
		Payload: ledger.ProjectRegisteredPayload{Project: name}}); err != nil {
		return nil, 0, 0, err
	}
	for _, r := range manifest.Repos {
		if err := emitImported(ledger.Input{
			EventID:    ledger.DeterministicID("repo", name, manifestRel, manifestDigest, r.Name),
			SourcePath: manifestRel, SourceSHA256: manifestDigest,
			EventType: ledger.RepositoryRegistered, Actor: ledger.ActorOwner, RecordedAt: manifestTime,
			Payload: ledger.RepositoryRegisteredPayload{Repo: r.Name, Path: r.Path, Remote: r.Remote}}); err != nil {
			return nil, 0, 0, err
		}
	}
	// Baselines in version order with their approvals.
	bnames, err := s.Store.List("plans/baselines/"+name, ".json")
	if err != nil {
		return nil, 0, 0, err
	}
	sort.Strings(bnames)
	var lastBase *domain.RoadmapBaseline
	var lastRaw []byte
	var lastRel string
	for _, bn := range bnames {
		rel := "plans/baselines/" + name + "/" + bn
		raw, err := s.Store.ReadFile(rel)
		if err != nil {
			return nil, 0, 0, err
		}
		digest := digestOf(raw)
		var base domain.RoadmapBaseline
		if err := json.Unmarshal(raw, &base); err != nil {
			return nil, 0, 0, err
		}
		at := rfc3339(base.CreatedAt)
		mksrc := func(kind, extra string) (string, string, string) {
			return ledger.DeterministicID(kind, name, rel, digest, extra), rel, digest
		}
		for _, src := range base.Sources {
			id, sp, sd := mksrc("source", src.Path)
			_ = sp
			if err := emitImported(ledger.Input{EventID: id, SourcePath: sp, SourceSHA256: sd,
				EventType: ledger.SourceDocumentRecorded, Actor: ledger.ActorTracker, RecordedAt: at,
				Payload: ledger.SourceDocumentRecordedPayload{Path: src.Path, SHA256: src.SHA256}}); err != nil {
				return nil, 0, 0, err
			}
		}
		if id, sp, sd := mksrc("roadmap", base.Version); true {
			_ = sp
			if err := emitImported(ledger.Input{EventID: id, SourcePath: sp, SourceSHA256: sd,
				EventType: ledger.RoadmapImported, Actor: ledger.ActorTracker, RecordedAt: at,
				Payload: ledger.RoadmapImportedPayload{Version: base.Version,
					Sources: docRefs(base.Sources), Items: len(base.Items)}}); err != nil {
				return nil, 0, 0, err
			}
		}
		for i := range base.Items {
			it := &base.Items[i]
			if id, sp, sd := mksrc("task", base.Version+":"+it.ID); true {
				_ = sp
				if err := emitImported(ledger.Input{EventID: id, SourcePath: sp, SourceSHA256: sd,
					EventType: ledger.TaskDefined, Actor: ledger.ActorTracker, TaskID: it.ID, RecordedAt: at,
					Payload: ledger.TaskDefinedPayload{Task: ledger.ItemDef{
						ID: it.ID, Title: it.Title, Kind: it.Kind, ParentID: it.ParentID,
						Criteria: it.Criteria, Scope: it.Scope, SourceRef: it.SourceRef, Aliases: it.Aliases,
					}}}); err != nil {
					return nil, 0, 0, err
				}
			}
		}
		if id, sp, sd := mksrc("baseline", base.Version); true {
			_ = sp
			if err := emitImported(ledger.Input{EventID: id, SourcePath: sp, SourceSHA256: sd,
				EventType: ledger.BaselineProposed, Actor: ledger.ActorTracker, RecordedAt: at,
				Payload: ledger.BaselineProposedPayload{Version: base.Version, Digest: digest}}); err != nil {
				return nil, 0, 0, err
			}
		}
		if base.ApprovedAt != nil && !base.ApprovedAt.IsZero() {
			if id, sp, sd := mksrc("approval", base.Version); true {
				_ = sp
				if err := emitImported(ledger.Input{EventID: id, SourcePath: sp, SourceSHA256: sd,
					EventType: ledger.BaselineApproved, Actor: ledger.ActorOwner, RecordedAt: rfc3339(*base.ApprovedAt),
					Payload: ledger.BaselineApprovedPayload{Version: base.Version, By: ledger.ActorOwner}}); err != nil {
					return nil, 0, 0, err
				}
			}
		}
		lastBase = &base
		lastRaw = raw
		lastRel = rel
	}
	// Seed the v1 taxonomy from the latest baseline. The derivation is new
	// (recorded now); the terms are verbatim history.
	if lastBase != nil {
		terms := semantics.SeedFromBaseline(lastBase)
		if err := emitImported(ledger.Input{
			EventID:    ledger.DeterministicID("taxonomy", name, lastRel, digestOf(lastRaw)),
			SourcePath: lastRel, SourceSHA256: digestOf(lastRaw),
			EventType: ledger.TaxonomyDefined, Actor: ledger.ActorTracker,
			RecordedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Payload:    ledger.TaxonomyDefinedPayload{Version: "v1", Terms: terms}}); err != nil {
			return nil, 0, 0, err
		}
	}
	// Prompts in name order.
	pnames, err := s.Store.List("plans/prompts", ".json")
	if err != nil {
		return nil, 0, 0, err
	}
	sort.Strings(pnames)
	for _, pn := range pnames {
		rel := "plans/prompts/" + pn
		raw, err := s.Store.ReadFile(rel)
		if err != nil {
			return nil, 0, 0, err
		}
		var rec domain.PromptRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		if rec.Project != name {
			continue
		}
		digest := digestOf(raw)
		if err := emitImported(ledger.Input{
			EventID:    ledger.DeterministicID("prompt", name, rel, digest),
			SourcePath: rel, SourceSHA256: digest,
			EventType: ledger.PromptPersisted, Actor: ledger.ActorTracker, TaskID: rec.Task,
			RecordedAt: rfc3339(rec.CreatedAt),
			Payload:    ledger.PromptPersistedPayload{PromptID: rec.ID, Task: rec.Task, SHA256: rec.SHA256}}); err != nil {
			return nil, 0, 0, err
		}
	}
	// Policy version referenced by this project.
	if p, err := s.GetProject(name); err == nil && p.PolicyVersion != "" {
		prel := "plans/policy/" + p.PolicyVersion + ".md"
		if praw, err := s.Store.ReadFile(prel); err == nil {
			pdigest := digestOf(praw)
			if err := emitImported(ledger.Input{
				EventID:    ledger.DeterministicID("policy", name, prel, pdigest),
				SourcePath: prel, SourceSHA256: pdigest,
				EventType: ledger.PolicyPublished, Actor: ledger.ActorOwner,
				RecordedAt: fileTime(s, prel),
				Payload:    ledger.PolicyPublishedPayload{Version: p.PolicyVersion, SHA256: pdigest}}); err != nil {
				return nil, 0, 0, err
			}
		}
	}
	// Sessions in name order with their reports in file order.
	snames, err := s.Store.List("plans/sessions", ".json")
	if err != nil {
		return nil, 0, 0, err
	}
	sort.Strings(snames)
	for _, sn := range snames {
		rel := "plans/sessions/" + sn
		raw, err := s.Store.ReadFile(rel)
		if err != nil {
			return nil, 0, 0, err
		}
		var ses domain.Session
		if err := json.Unmarshal(raw, &ses); err != nil {
			continue
		}
		if ses.Project != name {
			continue
		}
		sdigest := digestOf(raw)
		if err := emitImported(ledger.Input{
			EventID:    ledger.DeterministicID("session", name, rel, sdigest),
			SourcePath: rel, SourceSHA256: sdigest,
			EventType: ledger.AgentSessionStarted, Actor: ledger.ActorAgent,
			TaskID: ses.Task, RecordedAt: rfc3339(ses.CreatedAt),
			Payload: ledger.AgentSessionStartedPayload{Session: ses.ID, Agent: ses.Agent, Task: ses.Task, Key: ses.Key}}); err != nil {
			return nil, 0, 0, err
		}
		rrel := "plans/sessions/" + sn[:len(sn)-5] + ".reports.jsonl"
		rraw, err := s.Store.ReadFile(rrel)
		rdigest := ""
		if err == nil {
			rdigest = digestOf(rraw)
		}
		var reps []domain.Report
		_ = s.Store.ReadJSONL(rrel, func(msg json.RawMessage) error {
			var r domain.Report
			if err := json.Unmarshal(msg, &r); err != nil {
				return err
			}
			reps = append(reps, r)
			return nil
		})
		for i := range reps {
			r := &reps[i]
			typ, ok := kindToEvent[r.Kind]
			if !ok {
				continue
			}
			id := ledger.DeterministicID("report", name, rrel, rdigest, r.ID)
			base := ledger.Input{EventID: id, SourcePath: rrel, SourceSHA256: rdigest,
				EventType: typ, Actor: ledger.ActorAgent,
				AgentSessionID: ses.ID, TaskID: ses.Task, RecordedAt: rfc3339(r.CreatedAt)}
			switch typ {
			case ledger.ScopeChangeProposed:
				base.Payload = ledger.ScopeChangeProposedPayload{Session: ses.ID, Task: ses.Task, Body: r.Body, LegacyID: r.ID}
			case ledger.CompletionClaimSubmitted:
				base.Payload = ledger.CompletionClaimSubmittedPayload{Session: ses.ID, Task: ses.Task, Body: r.Body, LegacyID: r.ID}
			default:
				claim := ledger.ClaimPayload{Session: ses.ID, Task: ses.Task, Body: r.Body, Files: r.Files, LegacyID: r.ID}
				if r.Test != nil {
					claim.Test = &ledger.TestClaim{Command: r.Test.Command, ExitCode: r.Test.ExitCode, Output: r.Test.Output, Suite: r.Test.Suite}
				}
				switch typ {
				case ledger.AgentPlanSubmitted:
					base.Payload = ledger.AgentPlanSubmittedPayload{Claim: claim}
				case ledger.AgentProgressSubmitted:
					base.Payload = ledger.AgentProgressSubmittedPayload{Claim: claim}
				case ledger.AgentFilesClaimed:
					base.Payload = ledger.AgentFilesClaimedPayload{Claim: claim}
				case ledger.AgentTestsClaimed:
					base.Payload = ledger.AgentTestsClaimedPayload{Claim: claim}
				case ledger.AgentBlockerReported:
					base.Payload = ledger.AgentBlockerReportedPayload{Claim: claim}
				case ledger.AgentFindingReported:
					base.Payload = ledger.AgentFindingReportedPayload{Claim: claim}
				}
			}
			if err := emitImported(base); err != nil {
				return nil, 0, 0, err
			}
		}
	}
	// Assessments in name order (file digest referenced, never reinterpreted).
	anames, err := s.Store.List("plans/assessments/"+name, ".json")
	if err != nil {
		return nil, 0, 0, err
	}
	sort.Strings(anames)
	for _, an := range anames {
		rel := "plans/assessments/" + name + "/" + an
		raw, err := s.Store.ReadFile(rel)
		if err != nil {
			return nil, 0, 0, err
		}
		var a domain.Assessment
		if err := json.Unmarshal(raw, &a); err != nil {
			continue
		}
		digest := digestOf(raw)
		var sc []ledger.StatusCount
		counts := map[string]int{}
		for i := range a.Items {
			counts[a.Items[i].Status]++
		}
		for st, n := range counts {
			sc = append(sc, ledger.StatusCount{Status: st, Count: n})
		}
		sort.Slice(sc, func(i, j int) bool { return sc[i].Status < sc[j].Status })
		if err := emitImported(ledger.Input{
			EventID:    ledger.DeterministicID("assessment", name, rel, digest),
			SourcePath: rel, SourceSHA256: digest,
			EventType: ledger.AssessmentCreated, Actor: ledger.ActorTracker,
			RecordedAt: rfc3339(a.CreatedAt),
			Payload:    ledger.AssessmentCreatedPayload{Assessment: a.ID, Baseline: a.Baseline, Counts: sc, Digest: digest}}); err != nil {
			return nil, 0, 0, err
		}
	}
	// Acceptance records (approvals evidenced by files, nothing invented).
	rnames, err := s.Store.List("plans/records", ".json")
	if err != nil {
		return nil, 0, 0, err
	}
	sort.Strings(rnames)
	for _, rn := range rnames {
		prefix := "accept-" + name + "-"
		if len(rn) <= len(prefix) || rn[:len(prefix)] != prefix {
			continue
		}
		rel := "plans/records/" + rn
		raw, err := s.Store.ReadFile(rel)
		if err != nil {
			return nil, 0, 0, err
		}
		var rec struct {
			Task       string    `json:"task"`
			Note       string    `json:"note"`
			AcceptedAt time.Time `json:"accepted_at"`
		}
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		digest := digestOf(raw)
		if err := emitImported(ledger.Input{
			EventID:    ledger.DeterministicID("accept", name, rel, digest),
			SourcePath: rel, SourceSHA256: digest,
			EventType: ledger.WorkAccepted, Actor: ledger.ActorOwner, TaskID: rec.Task,
			RecordedAt: rfc3339(rec.AcceptedAt),
			Payload:    ledger.WorkAcceptedPayload{Task: rec.Task, By: ledger.ActorOwner, Note: rec.Note}}); err != nil {
			return nil, 0, 0, err
		}
	}
	return pm, added, skipped, nil
}

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func fileTime(s *Service, rel string) string {
	fi, err := os.Stat(filepath.Join(s.Store.Root(), rel))
	if err != nil {
		return ""
	}
	return fi.ModTime().UTC().Format(time.RFC3339Nano)
}
