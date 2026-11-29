package service

import (
	"fmt"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/probe"
)

// ProbeFolder inspects a folder and returns the ranked result. Read-only:
// it writes nothing and adopts nothing.
func (s *Service) ProbeFolder(folder, name string) (*probe.Result, error) {
	return probe.Inspect(folder, name)
}

// WriteDraft persists an inspection as a review draft. Drafts use the
// .draft.json suffix so discovery and import ignore them until adopted.
// Drafts are write-once: re-probing requires the owner to remove the old
// draft by hand first (Tracker itself never deletes).
func (s *Service) WriteDraft(r *probe.Result) (string, error) {
	rel := "plans/projects/" + r.Name + ".draft.json"
	if s.Store.Exists(rel) {
		return "", fmt.Errorf("draft %s exists; remove it explicitly to re-probe", rel)
	}
	if err := s.Store.WriteJSON(rel, r.DraftManifest()); err != nil {
		return "", err
	}
	return rel, nil
}

// AdoptDraft validates a draft and promotes it to a live manifest,
// refusing to overwrite an existing one. The draft file stays on disk as
// the review artifact; adoption is recorded by registration events, so
// nothing is ever deleted.
func (s *Service) AdoptDraft(name string, auth ownerauth.Grant) error {
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "adopt-draft", name, "", "")); err != nil {
		return err
	}
	draft := "plans/projects/" + name + ".draft.json"
	live := "plans/projects/" + name + ".json"
	var p domain.Project
	if err := s.Store.ReadJSON(draft, &p); err != nil {
		return fmt.Errorf("no draft for %s: %w", name, err)
	}
	if s.Store.Exists(live) {
		return fmt.Errorf("project %s already exists; remove it explicitly to re-adopt", name)
	}
	if err := checkProject(&p); err != nil {
		return fmt.Errorf("draft invalid: %w", err)
	}
	if err := s.Store.WriteJSON(live, &p); err != nil {
		return err
	}
	l, err := s.ledgerFor(p.Name)
	if err != nil {
		return err
	}
	if _, _, err := emit(l, ledger.Input{
		EventID:   ledger.DeterministicID("project", p.Name),
		ProjectID: p.Name, EventType: ledger.ProjectRegistered, Actor: ledger.ActorOwner,
		Payload: ledger.ProjectRegisteredPayload{Project: p.Name},
	}); err != nil {
		return err
	}
	for _, r := range p.Repos {
		if _, _, err := emit(l, ledger.Input{
			EventID:   ledger.DeterministicID("repo", p.Name, r.Name),
			ProjectID: p.Name, EventType: ledger.RepositoryRegistered, Actor: ledger.ActorOwner,
			Payload: ledger.RepositoryRegisteredPayload{Repo: r.Name, Path: r.Path, Remote: r.Remote},
		}); err != nil {
			return err
		}
	}
	return nil
}
