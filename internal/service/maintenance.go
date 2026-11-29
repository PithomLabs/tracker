package service

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/roadmaps"
)

// guardProjectName rejects empty, traversal-bearing, or separator-bearing
// project names on maintenance paths. Backup and reset delete or copy
// outside the Store's own join checks, so they enforce this first.
// (Full project-name validation for all boundaries remains F-11 work.)
func guardProjectName(name string) error {
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return fmt.Errorf("invalid project name %q", name)
	}
	return nil
}

// ProjectStateFiles enumerates every state file belonging to one project,
// as root-relative paths in sorted order. Backup and reset share this so
// the archived set and the deleted set can never disagree. See
// plans/reset-backup-plan.md §1 for the covered set and exclusions.
func (s *Service) ProjectStateFiles(project string) ([]string, error) {
	if err := guardProjectName(project); err != nil {
		return nil, err
	}
	var out []string
	add := func(rel string) {
		if s.Store.Exists(rel) {
			out = append(out, rel)
		}
	}
	add("plans/projects/" + project + ".json")
	add("plans/projects/" + project + ".draft.json")
	for _, dir := range []string{"plans/baselines/" + project, "plans/assessments/" + project, "plans/projections/" + project} {
		names, err := s.Store.List(dir, ".json")
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			out = append(out, dir+"/"+n)
		}
	}
	// The ledger file itself; the sidecar .lock is deliberately excluded
	// (created-once/never-deleted inode, carries no state).
	add("plans/ledger/" + project + ".jsonl")
	// Global dirs filtered by embedded project field.
	ctxNames, err := s.Store.List("plans/contexts", ".json")
	if err != nil {
		return nil, err
	}
	for _, n := range ctxNames {
		rel := "plans/contexts/" + n
		var snap domain.ContextSnapshot
		if err := s.Store.ReadJSON(rel, &snap); err != nil {
			return nil, fmt.Errorf("context %s: %w", n, err)
		}
		if snap.Project == project {
			out = append(out, rel)
		}
	}
	prmNames, err := s.Store.List("plans/prompts", ".json")
	if err != nil {
		return nil, err
	}
	for _, n := range prmNames {
		rel := "plans/prompts/" + n
		var rec domain.PromptRecord
		if err := s.Store.ReadJSON(rel, &rec); err != nil {
			return nil, fmt.Errorf("prompt %s: %w", n, err)
		}
		if rec.Project == project {
			out = append(out, rel)
			add(strings.TrimSuffix(rel, ".json") + ".md")
		}
	}
	sesNames, err := s.Store.List("plans/sessions", ".json")
	if err != nil {
		return nil, err
	}
	for _, n := range sesNames {
		rel := "plans/sessions/" + n
		var ses domain.Session
		if err := s.Store.ReadJSON(rel, &ses); err != nil {
			return nil, fmt.Errorf("session %s: %w", n, err)
		}
		if ses.Project == project {
			out = append(out, rel)
			add(strings.TrimSuffix(rel, ".json") + ".reports.jsonl")
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("project %s: no state found", project)
	}
	sort.Strings(out)
	return out, nil
}

// HasNativeOwnerEvents reports whether the project's ledger contains
// owner-actor native events (the historical-disposition case). Reset
// requires explicit acknowledgment when true.
func (s *Service) HasNativeOwnerEvents(project string) (bool, error) {
	if err := guardProjectName(project); err != nil {
		return false, err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return false, err
	}
	events, err := l.Read()
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	for i := range events {
		if events[i].Actor == ledger.ActorOwner && events[i].Origin == "native" {
			return true, nil
		}
	}
	return false, nil
}

// BackupManifest describes one project backup archive.
type BackupManifest struct {
	Version   int               `json:"tracker_backup_version"`
	Project   string            `json:"project"`
	CreatedAt time.Time         `json:"created_at"`
	Files     []BackupFileEntry `json:"files"`
	Seq       int               `json:"ledger_sequence"`
	GovRev    int               `json:"governance_revision"`
}

// BackupFileEntry is one archived file with its integrity digest.
type BackupFileEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// BackupProject archives one project's full state set plus a manifest
// into destDir (created). destDir must be absolute. The credential is
// never included. Read-only; needs no owner grant.
func (s *Service) BackupProject(project, destDir string) (string, error) {
	files, err := s.ProjectStateFiles(project)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(destDir) {
		return "", fmt.Errorf("backup destination must be absolute: %s", destDir)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	stamp := time.Now().UTC().Format("20060102-150405")
	base := fmt.Sprintf("tracker-backup-%s-%s", project, stamp)
	archPath := filepath.Join(destDir, base+".tar.gz")
	man := BackupManifest{Version: 1, Project: project, CreatedAt: time.Now().UTC()}
	if l, err := s.ledgerFor(project); err == nil {
		if seq, gov, err := l.Head(); err == nil {
			man.Seq, man.GovRev = seq, gov
		}
	}
	fh, err := os.OpenFile(archPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	gz := gzip.NewWriter(fh)
	tw := tar.NewWriter(gz)
	failed := true
	defer func() {
		tw.Close()
		gz.Close()
		fh.Close()
		if failed {
			os.Remove(archPath)
		}
	}()
	for _, rel := range files {
		abs, err := s.Store.Abs(rel)
		if err != nil {
			return "", err
		}
		raw, err := os.ReadFile(abs)
		if err != nil {
			return "", fmt.Errorf("backup %s: %w", rel, err)
		}
		sum := sha256.Sum256(raw)
		man.Files = append(man.Files, BackupFileEntry{Path: rel, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(raw))})
		if err := tw.WriteHeader(&tar.Header{Name: rel, Mode: 0o644, Size: int64(len(raw))}); err != nil {
			return "", err
		}
		if _, err := tw.Write(raw); err != nil {
			return "", err
		}
	}
	manRaw, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		return "", err
	}
	if err := tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o644, Size: int64(len(manRaw))}); err != nil {
		return "", err
	}
	if _, err := tw.Write(manRaw); err != nil {
		return "", err
	}
	failed = false
	return archPath, nil
}

// ResetReport describes one project reset.
type ResetReport struct {
	Project   string   `json:"project"`
	Backup    string   `json:"backup"`
	Removed   []string `json:"removed"`
	Leftovers []string `json:"leftovers,omitempty"`
}

// ResetProject deletes one project's full state set. Owner-only: auth
// must cover this exact operation. A fresh backup is mandatory (there
// is no --no-backup); native owner history additionally requires
// acknowledgeOwnerHistory. Deletion holds the project ledger lock.
func (s *Service) ResetProject(project, backupDir string, acknowledgeOwnerHistory bool, auth ownerauth.Grant) (*ResetReport, error) {
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "reset-project", project, "", "")); err != nil {
		return nil, err
	}
	files, err := s.ProjectStateFiles(project)
	if err != nil {
		return nil, err
	}
	if owned, err := s.HasNativeOwnerEvents(project); err != nil {
		return nil, err
	} else if owned && !acknowledgeOwnerHistory {
		return nil, fmt.Errorf("project %s holds native owner history: explicit acknowledgment required", project)
	}
	arch, err := s.BackupProject(project, backupDir)
	if err != nil {
		return nil, err
	}
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	unlock, err := l.Lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	rep := &ResetReport{Project: project, Backup: arch}
	for _, rel := range files {
		abs, err := s.Store.Abs(rel)
		if err != nil {
			return nil, err
		}
		if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("reset %s: %w", rel, err)
		}
		if _, err := os.Stat(abs); err == nil {
			rep.Leftovers = append(rep.Leftovers, rel)
		} else {
			rep.Removed = append(rep.Removed, rel)
		}
	}
	// Best-effort removal of now-empty project dirs; survivors stay.
	for _, dir := range []string{"plans/baselines/" + project, "plans/assessments/" + project, "plans/projections/" + project} {
		if abs, err := s.Store.Abs(dir); err == nil {
			os.Remove(abs)
		}
	}
	return rep, nil
}

// updateMu serializes source updates per project inside this process.
// Cross-process serialization comes from the ledger maintenance flock;
// both are always taken together, in-process first.
var updateMu = struct {
	sync.Mutex
	m map[string]*sync.Mutex
}{m: map[string]*sync.Mutex{}}

func updateMutex(project string) *sync.Mutex {
	updateMu.Lock()
	defer updateMu.Unlock()
	if mu, ok := updateMu.m[project]; ok {
		return mu
	}
	mu := &sync.Mutex{}
	updateMu.m[project] = mu
	return mu
}

// SourceUpdateReceipt is the receipt for a registered roadmap-source change.
type SourceUpdateReceipt struct {
	Project        string          `json:"project"`
	Previous       []ledger.DocRef `json:"previous"`
	New            []ledger.DocRef `json:"new"`
	EventID        string          `json:"event_id"`
	AlreadyCurrent bool            `json:"already_current,omitempty"`
}

// latestSourceUpdate returns the newest RoadmapSourceUpdated event and
// payload, or nils when none exists.
func (s *Service) latestSourceUpdate(project string) (*ledger.Envelope, *ledger.RoadmapSourceUpdatedPayload, error) {
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, nil, err
	}
	events, err := l.Read()
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	for i := len(events) - 1; i >= 0; i-- {
		e := &events[i]
		if e.EventType != ledger.RoadmapSourceUpdated {
			continue
		}
		var pl ledger.RoadmapSourceUpdatedPayload
		if err := jsonUnmarshal(e.Payload, &pl); err != nil {
			return nil, nil, fmt.Errorf("source update %s: corrupt payload", e.EventID)
		}
		return e, &pl, nil
	}
	return nil, nil, nil
}

func toDocRefs(srcs []domain.SourceDoc) []ledger.DocRef {
	var out []ledger.DocRef
	for _, d := range srcs {
		out = append(out, ledger.DocRef{Path: d.Path, SHA256: d.SHA256})
	}
	return out
}

// normalizeSourcePaths renders manifest-form paths the way harvest
// records them (bare paths gain the single repo's prefix), so manifest
// state and event payloads compare apples-to-apples.
func normalizeSourcePaths(p *domain.Project, paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, pa := range paths {
		if strings.Contains(pa, ":") || len(p.Repos) != 1 {
			out = append(out, pa)
			continue
		}
		out = append(out, p.Repos[0].Name+":"+pa)
	}
	return out
}

func sourcePaths(srcs []domain.RoadmapSource) []string {
	var out []string
	for _, s := range srcs {
		out = append(out, s.Path)
	}
	return out
}

func docPaths(docs []ledger.DocRef) []string {
	var out []string
	for _, d := range docs {
		out = append(out, d.Path)
	}
	return out
}

func samePaths(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// checkSourcesConsistent refuses harvest/import against a stale or torn
// manifest after an interrupted source update. It returns nil when no
// update is pending or the manifest reflects the latest update event.
func (s *Service) checkSourcesConsistent(project string) error {
	p, err := s.GetProject(project)
	if err != nil {
		if s.Store.Exists("plans/projects/" + project + ".json") {
			if ev, _, lerr := s.latestSourceUpdate(project); lerr == nil && ev != nil {
				return fmt.Errorf("project %s: manifest unreadable with a pending source update (event %s); restore %s from its pre-update backup, then retry update-sources", project, ev.EventID, "plans/projects/"+project+".json")
			}
		}
		return nil
	}
	ev, pl, err := s.latestSourceUpdate(project)
	if err != nil || ev == nil {
		return err
	}
	cur := normalizeSourcePaths(p, sourcePaths(p.RoadmapSources))
	if samePaths(cur, docPaths(pl.New)) {
		return nil
	}
	if samePaths(cur, docPaths(pl.Previous)) {
		return fmt.Errorf("project %s: incomplete source update (event %s recorded, manifest still shows previous sources); retry update-sources to complete", project, ev.EventID)
	}
	return fmt.Errorf("project %s: manifest sources match neither the latest update event nor its predecessor; inspect manually before proceeding", project)
}

// atomicWriteJSON writes v as indented JSON at rel via temp-file +
// rename with file and directory fsync.
func (s *Service) atomicWriteJSON(rel string, v any) error {
	abs, err := s.Store.Abs(rel)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	dir := filepath.Dir(abs)
	tmp, err := os.CreateTemp(dir, ".tmp-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, abs); err != nil {
		return err
	}
	if dh, err := os.Open(dir); err == nil {
		dh.Sync()
		dh.Close()
	}
	return nil
}

// UpdateSources registers a new roadmap-source list for a project.
// Owner-only (exact-op grant). Event-first with idempotent retry:
// same desired sources complete without duplicating the event.
// The manifest backup precedes everything mutating.
func (s *Service) UpdateSources(project string, paths []string, auth ownerauth.Grant) (*SourceUpdateReceipt, error) {
	if err := guardProjectName(project); err != nil {
		return nil, err
	}
	params := strings.Join(paths, "\x00")
	if err := ownerauth.Verify(auth, ownerauth.OpFingerprint(s.Root(), "update-sources", project, "", params)); err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("update-sources: at least one source required")
	}
	mu := updateMutex(project)
	mu.Lock()
	defer mu.Unlock()
	l, err := s.ledgerFor(project)
	if err != nil {
		return nil, err
	}
	unlock, err := l.MaintenanceLock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	p, err := s.GetProject(project)
	if err != nil {
		return nil, err
	}
	// Desired manifest: same project, new sources (kind fixed markdown).
	want := *p
	want.RoadmapSources = nil
	for _, pa := range paths {
		want.RoadmapSources = append(want.RoadmapSources, domain.RoadmapSource{Path: pa, Kind: "markdown"})
	}
	// Validate desired sources through the real harvest path (repo
	// allowlist, escape refusal, readability) plus symlink containment.
	var states []domain.RepoState
	for _, r := range p.Repos {
		states = append(states, inspectRepo(p.Name, r))
	}
	draft, err := roadmaps.Harvest(&want, states)
	if err != nil {
		return nil, err
	}
	if err := s.checkSourceSymlinks(p, paths); err != nil {
		return nil, err
	}
	// Previous refs: best effort (empty digests when unreadable).
	var prev []ledger.DocRef
	if old, err := roadmaps.Harvest(p, states); err == nil {
		prev = toDocRefs(old.Sources)
	} else {
		for _, s := range p.RoadmapSources {
			prev = append(prev, ledger.DocRef{Path: s.Path})
		}
	}
	// Idempotency + incomplete-op completion against the latest event.
	// All comparisons use harvest-normalized paths on both sides.
	cur := normalizeSourcePaths(p, sourcePaths(p.RoadmapSources))
	wantPaths := normalizeSourcePaths(p, paths)
	if ev, pl, err := s.latestSourceUpdate(project); err != nil {
		return nil, err
	} else if ev != nil {
		if samePaths(cur, wantPaths) && samePaths(docPaths(pl.New), wantPaths) {
			return &SourceUpdateReceipt{Project: project, Previous: prev, New: pl.New, EventID: ev.EventID, AlreadyCurrent: true}, nil
		}
		if samePaths(cur, docPaths(pl.Previous)) && samePaths(wantPaths, docPaths(pl.New)) {
			if err := s.atomicWriteJSON("plans/projects/"+project+".json", &want); err != nil {
				return nil, err
			}
			return &SourceUpdateReceipt{Project: project, Previous: prev, New: pl.New, EventID: ev.EventID}, nil
		}
		if samePaths(cur, docPaths(pl.Previous)) {
			return nil, fmt.Errorf("project %s: a different source update is pending (event %s); complete it first, then retry", project, ev.EventID)
		}
	} else if samePaths(cur, wantPaths) {
		return &SourceUpdateReceipt{Project: project, Previous: prev, New: prev}, nil
	}
	// Manifest backup precedes all mutation.
	manRaw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	recDir := filepath.Join(s.Store.Root(), "plans", "records")
	if err := os.MkdirAll(recDir, 0o755); err != nil {
		return nil, err
	}
	backupRel := fmt.Sprintf("plans/records/manifest-%s-%s.json", project, time.Now().UTC().Format("20060102-150405"))
	if err := s.Store.WriteFile(backupRel, append(manRaw, '\n'), 0o644); err != nil {
		return nil, err
	}
	fp := ownerauth.OpFingerprint(s.Root(), "update-sources", project, "", params)
	e, err := l.Append(ledger.Input{
		ProjectID: project, EventType: ledger.RoadmapSourceUpdated, Actor: ledger.ActorOwner,
		Payload: ledger.RoadmapSourceUpdatedPayload{Previous: prev, New: toDocRefs(draft.Sources), Fingerprint: fp},
	})
	if err != nil {
		return nil, err
	}
	if err := s.atomicWriteJSON("plans/projects/"+project+".json", &want); err != nil {
		return nil, fmt.Errorf("event %s recorded but manifest write failed: retry update-sources to complete: %w", e.EventID, err)
	}
	return &SourceUpdateReceipt{Project: project, Previous: prev, New: toDocRefs(draft.Sources), EventID: e.EventID}, nil
}

// checkSourceSymlinks requires every source to resolve inside its
// allowlisted repo after symlink evaluation.
func (s *Service) checkSourceSymlinks(p *domain.Project, paths []string) error {
	byName := map[string]domain.RepoRef{}
	for _, r := range p.Repos {
		byName[r.Name] = r
	}
	for _, src := range paths {
		repo, rel := src, ""
		if i := strings.Index(src, ":"); i > 0 {
			repo, rel = src[:i], src[i+1:]
		} else if len(p.Repos) == 1 {
			repo, rel = p.Repos[0].Name, src
		} else {
			return fmt.Errorf("roadmap source %q: use repo:path form", src)
		}
		ref, ok := byName[repo]
		if !ok {
			return fmt.Errorf("roadmap source %q: unknown repo %q", src, repo)
		}
		realRepo, err := filepath.EvalSymlinks(ref.Path)
		if err != nil {
			return fmt.Errorf("roadmap source %q: %w", src, err)
		}
		realAbs, err := filepath.EvalSymlinks(filepath.Join(ref.Path, filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("roadmap source %q: %w", src, err)
		}
		if realAbs != realRepo && !strings.HasPrefix(realAbs, realRepo+string(os.PathSeparator)) {
			return fmt.Errorf("roadmap source %q escapes its repo", src)
		}
	}
	return nil
}
