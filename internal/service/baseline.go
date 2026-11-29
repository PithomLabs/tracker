package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/roadmaps"
	"github.com/PithomLabs/tracker/internal/semantics"
)

var versionRe = regexp.MustCompile(`^v(\d+)\.json$`)

// ImportRoadmap harvests a project's sources and saves a proposed baseline.
func (s *Service) ImportRoadmap(project string) (string, error) {
	if err := s.checkSourcesConsistent(project); err != nil {
		return "", err
	}
	p, err := s.GetProject(project)
	if err != nil {
		return "", err
	}
	var states []domain.RepoState
	for _, r := range p.Repos {
		states = append(states, inspectRepo(p.Name, r))
	}
	base, err := roadmaps.Harvest(p, states)
	if err != nil {
		return "", err
	}
	version, err := s.nextVersion(project)
	if err != nil {
		return "", err
	}
	base.Version = version
	rel := "plans/baselines/" + project + "/" + version + ".json"
	if err := s.Store.WriteJSON(rel, base); err != nil {
		return "", err
	}
	if err := s.emitImportEvents(p, base); err != nil {
		return "", err
	}
	return version, nil
}

// emitImportEvents records establishment events for an import. All IDs are
// deterministic, so re-importing unchanged content appends nothing new.
func (s *Service) emitImportEvents(p *domain.Project, base *domain.RoadmapBaseline) error {
	l, err := s.ledgerFor(p.Name)
	if err != nil {
		return err
	}
	actor := ledger.ActorTracker
	if _, _, err := emit(l, ledger.Input{
		EventID:   ledger.DeterministicID("project", p.Name),
		ProjectID: p.Name, EventType: ledger.ProjectRegistered, Actor: actor,
		Payload: ledger.ProjectRegisteredPayload{Project: p.Name},
	}); err != nil {
		return err
	}
	for _, r := range p.Repos {
		if _, _, err := emit(l, ledger.Input{
			EventID:   ledger.DeterministicID("repo", p.Name, r.Name),
			ProjectID: p.Name, EventType: ledger.RepositoryRegistered, Actor: actor,
			Payload: ledger.RepositoryRegisteredPayload{Repo: r.Name, Path: r.Path, Remote: r.Remote},
		}); err != nil {
			return err
		}
	}
	for _, src := range base.Sources {
		if _, _, err := emit(l, ledger.Input{
			EventID:   ledger.DeterministicID("source", p.Name, src.Path, src.SHA256),
			ProjectID: p.Name, EventType: ledger.SourceDocumentRecorded, Actor: actor,
			Payload: ledger.SourceDocumentRecordedPayload{Path: src.Path, SHA256: src.SHA256},
		}); err != nil {
			return err
		}
	}
	if _, _, err := emit(l, ledger.Input{
		EventID:   ledger.DeterministicID("roadmap", p.Name, base.Version),
		ProjectID: p.Name, EventType: ledger.RoadmapImported, Actor: actor,
		Payload: ledger.RoadmapImportedPayload{Version: base.Version,
			Sources: docRefs(base.Sources), Items: len(base.Items)},
	}); err != nil {
		return err
	}
	for i := range base.Items {
		it := &base.Items[i]
		if _, _, err := emit(l, ledger.Input{
			EventID:   ledger.DeterministicID("task", p.Name, base.Version, it.ID),
			ProjectID: p.Name, EventType: ledger.TaskDefined, Actor: actor, TaskID: it.ID,
			Payload: ledger.TaskDefinedPayload{Task: ledger.ItemDef{
				ID: it.ID, Title: it.Title, Kind: it.Kind, ParentID: it.ParentID,
				Criteria: it.Criteria, Scope: it.Scope, SourceRef: it.SourceRef, Aliases: it.Aliases,
			}},
		}); err != nil {
			return err
		}
	}
	digest, err := s.baselineDigest(p.Name, base.Version)
	if err != nil {
		return err
	}
	if _, _, err := emit(l, ledger.Input{
		EventID:   ledger.DeterministicID("baseline", p.Name, base.Version),
		ProjectID: p.Name, EventType: ledger.BaselineProposed, Actor: actor,
		Payload: ledger.BaselineProposedPayload{Version: base.Version, Digest: digest},
	}); err != nil {
		return err
	}
	return s.emitTaxonomy(p.Name, base)
}

// emitTaxonomy defines the v1 contract or amends it with newly seen terms.
func (s *Service) emitTaxonomy(project string, base *domain.RoadmapBaseline) error {
	l, err := s.ledgerFor(project)
	if err != nil {
		return err
	}
	current, err := s.Taxonomy(project)
	if err != nil {
		return err
	}
	seeded := semantics.SeedFromBaseline(base)
	if current.Version == "v0" {
		_, _, err := emit(l, ledger.Input{
			EventID:   ledger.DeterministicID("taxonomy", project, "v1"),
			ProjectID: project, EventType: ledger.TaxonomyDefined, Actor: ledger.ActorTracker,
			Payload: ledger.TaxonomyDefinedPayload{Version: "v1", Terms: seeded},
		})
		return err
	}
	have := map[string]bool{}
	for _, t := range current.Terms {
		have[t.Term] = true
	}
	var added []ledger.Term
	for _, t := range seeded {
		if !have[t.Term] {
			added = append(added, t)
		}
	}
	if len(added) == 0 {
		return nil
	}
	next := "v" + nextTaxonomyVersion(current.Version)
	_, _, err = emit(l, ledger.Input{
		EventID:   ledger.DeterministicID("taxonomy", project, next, base.Version),
		ProjectID: project, EventType: ledger.TaxonomyAmended, Actor: ledger.ActorTracker,
		Payload: ledger.TaxonomyAmendedPayload{Version: next, AddTerms: added},
	})
	return err
}

func docRefs(srcs []domain.SourceDoc) []ledger.DocRef {
	var out []ledger.DocRef
	for _, s := range srcs {
		out = append(out, ledger.DocRef{Path: s.Path, SHA256: s.SHA256})
	}
	return out
}

func nextTaxonomyVersion(v string) string {
	n, err := strconv.Atoi(strings.TrimPrefix(v, "v"))
	if err != nil || n < 1 {
		return "?"
	}
	return strconv.Itoa(n + 1)
}

func (s *Service) baselineDigest(project, version string) (string, error) {
	raw, err := s.Store.ReadFile("plans/baselines/" + project + "/" + version + ".json")
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func (s *Service) nextVersion(project string) (string, error) {
	names, err := s.Store.List("plans/baselines/"+project, ".json")
	if err != nil {
		return "", err
	}
	max := 0
	for _, n := range names {
		if m := versionRe.FindStringSubmatch(n); m != nil {
			if v, err := strconv.Atoi(m[1]); err == nil && v > max {
				max = v
			}
		}
	}
	return "v" + strconv.Itoa(max+1), nil
}

// ApproveBaseline records owner approval as an event. The baseline file
// is never rewritten; approval lives in the projection.
func (s *Service) ApproveBaseline(project, version string, auth ownerauth.Grant) error {
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "approve-baseline", project, version, "")); err != nil {
		return err
	}
	return s.decideBaseline(project, version, ledger.BaselineApproved, "")
}

// RejectBaseline records owner rejection as an event.
func (s *Service) RejectBaseline(project, version string, reason string, auth ownerauth.Grant) error {
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "reject-baseline", project, version, reason)); err != nil {
		return err
	}
	return s.decideBaseline(project, version, ledger.BaselineRejected, reason)
}

func (s *Service) decideBaseline(project, version string, typ ledger.EventType, reason string) error {
	if _, err := s.baselineFile(project, version); err != nil {
		return err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return err
	}
	payload := any(ledger.BaselineApprovedPayload{Version: version, By: ledger.ActorOwner})
	if typ == ledger.BaselineRejected {
		payload = ledger.BaselineRejectedPayload{Version: version, By: ledger.ActorOwner, Reason: reason}
	}
	_, err = l.Append(ledger.Input{
		ProjectID: project, EventType: typ, Actor: ledger.ActorOwner, Payload: payload,
	})
	return err
}

// GetBaseline loads one baseline version with approval status overlaid
// from the ledger (latest decision wins; default proposed).
func (s *Service) GetBaseline(project, version string) (*domain.RoadmapBaseline, error) {
	base, err := s.baselineFile(project, version)
	if err != nil {
		return nil, err
	}
	status, at, err := s.baselineDecision(project, version)
	if err != nil {
		return nil, err
	}
	base.Status = status
	base.ApprovedAt = at
	return base, nil
}

func (s *Service) baselineFile(project, version string) (*domain.RoadmapBaseline, error) {
	var base domain.RoadmapBaseline
	if err := s.Store.ReadJSON("plans/baselines/"+project+"/"+version+".json", &base); err != nil {
		return nil, err
	}
	for i := range base.Items {
		if err := base.Items[i].ValidateRole(); err != nil {
			return nil, err
		}
	}
	return &base, nil
}

// actionableItems returns the work items of a baseline: every item
// whose role is actionable (explicit task, or absent role on records
// predating the distinction — historical behavior preserved exactly).
func actionableItems(items []domain.RoadmapItem) []domain.RoadmapItem {
	out := make([]domain.RoadmapItem, 0, len(items))
	for _, it := range items {
		if it.Actionable() {
			out = append(out, it)
		}
	}
	return out
}

// baselineDecision returns the current status from decision events.
func (s *Service) baselineDecision(project, version string) (string, *time.Time, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return "", nil, err
	}
	events, err := l.Read()
	if err != nil {
		return "", nil, err
	}
	status := domain.BaselineProposed
	var at *time.Time
	for i := range events {
		e := &events[i]
		switch e.EventType {
		case ledger.BaselineApproved:
			var p ledger.BaselineApprovedPayload
			if jsonUnmarshal(e.Payload, &p) != nil || p.Version != version {
				continue
			}
			status = domain.BaselineApproved
			t, _ := time.Parse(time.RFC3339Nano, e.RecordedAt)
			at = &t
		case ledger.BaselineRejected:
			var p ledger.BaselineRejectedPayload
			if jsonUnmarshal(e.Payload, &p) != nil || p.Version != version {
				continue
			}
			status = "rejected"
			at = nil
		}
	}
	return status, at, nil
}

// LatestBaseline returns the highest version, optionally approved-only.
func (s *Service) LatestBaseline(project string, approvedOnly bool) (*domain.RoadmapBaseline, error) {
	names, err := s.Store.List("plans/baselines/"+project, ".json")
	if err != nil {
		return nil, err
	}
	var versions []string
	for _, n := range names {
		if m := versionRe.FindStringSubmatch(n); m != nil {
			versions = append(versions, "v"+m[1])
		}
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("project %s: no baselines", project)
	}
	sort.Slice(versions, func(i, j int) bool { return vnum(versions[i]) > vnum(versions[j]) })
	for _, v := range versions {
		base, err := s.GetBaseline(project, v)
		if err != nil {
			return nil, err
		}
		if !approvedOnly || base.Status == domain.BaselineApproved {
			return base, nil
		}
	}
	return nil, fmt.Errorf("project %s: no approved baseline", project)
}

func vnum(v string) int {
	n, _ := strconv.Atoi(v[1:])
	return n
}

// HarvestDraft builds an unsaved baseline draft for inspection.
func (s *Service) HarvestDraft(project string) (*domain.RoadmapBaseline, error) {
	if err := s.checkSourcesConsistent(project); err != nil {
		return nil, err
	}
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	var states []domain.RepoState
	for _, r := range p.Repos {
		states = append(states, inspectRepo(p.Name, r))
	}
	return roadmaps.Harvest(p, states)
}
