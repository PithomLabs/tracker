package ledger

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ErrDuplicate is returned with the EXISTING envelope when an event ID or
// idempotency key was already recorded. Callers treat it as success with
// the original receipt, never as a new event.
var ErrDuplicate = errors.New("ledger: duplicate event")

// Input carries one append request. Native callers leave ID/RecordedAt
// empty for server assignment; imports set every field explicitly.
type Input struct {
	EventID        string
	ProjectID      string
	EventType      EventType
	Actor          string
	AgentSessionID string
	TaskID         string
	ContextID      string
	IdempotencyKey string
	Origin         string
	SourcePath     string
	SourceSHA256   string
	RecordedAt     string
	Payload        any
}

var validActors = map[string]bool{ActorTracker: true, ActorOwner: true, ActorAgent: true}
var validTypes = func() map[EventType]bool {
	m := map[EventType]bool{}
	for _, t := range AllTypes() {
		m[t] = true
	}
	return m
}()

var muByFile = struct {
	sync.Mutex
	m map[string]*sync.Mutex
}{m: map[string]*sync.Mutex{}}

func fileMutex(path string) *sync.Mutex {
	muByFile.Lock()
	defer muByFile.Unlock()
	if mu, ok := muByFile.m[path]; ok {
		return mu
	}
	mu := &sync.Mutex{}
	muByFile.m[path] = mu
	return mu
}

// Ledger is one project's append-only log: <dir>/<project>.jsonl with a
// sidecar lock file <dir>/<project>.lock (created once, never deleted).
type Ledger struct {
	path     string
	lockPath string
	mu       *sync.Mutex
}

// Open prepares the ledger paths, creating the directory. It writes nothing.
func Open(dir, project string) (*Ledger, error) {
	if project == "" {
		return nil, fmt.Errorf("ledger: empty project")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, project+".jsonl")
	return &Ledger{path: path, lockPath: filepath.Join(dir, project+".lock"), mu: fileMutex(path)}, nil
}

// MaintenanceLock exclusively locks the project for maintenance that must
// not interleave (source updates). It uses a dedicated sidecar inode so
// ledger appends inside the critical section can never self-deadlock.
func (l *Ledger) MaintenanceLock() (func(), error) {
	return lockFile(l.lockPath + ".update")
}

// Lock exclusively locks the project for whole-log maintenance (reset).
// It takes the same in-process mutex and sidecar flock as Append, in the
// same order; callers must not call Append while holding it.
func (l *Ledger) Lock() (func(), error) {
	l.mu.Lock()
	unlock, err := lockFile(l.lockPath)
	if err != nil {
		l.mu.Unlock()
		return nil, fmt.Errorf("ledger: lock: %w", err)
	}
	return func() {
		unlock()
		l.mu.Unlock()
	}, nil
}

// Append validates, sequences, chains, and durably appends one event.
func (l *Ledger) Append(in Input) (*Envelope, error) {
	if in.ProjectID == "" {
		return nil, fmt.Errorf("ledger: empty project_id")
	}
	if !validTypes[in.EventType] {
		return nil, fmt.Errorf("ledger: unknown event type %q", in.EventType)
	}
	if !validActors[in.Actor] {
		return nil, fmt.Errorf("ledger: unknown actor %q", in.Actor)
	}
	if in.Origin == "" {
		in.Origin = "native"
	}
	if in.Origin != "native" && in.Origin != "imported" {
		return nil, fmt.Errorf("ledger: bad origin %q", in.Origin)
	}
	if in.Origin == "imported" && (in.SourcePath == "" || in.SourceSHA256 == "") {
		return nil, fmt.Errorf("ledger: imported events need source path + digest")
	}
	payload, err := json.Marshal(in.Payload)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	unlock, err := lockFile(l.lockPath)
	if err != nil {
		return nil, fmt.Errorf("ledger: lock: %w", err)
	}
	defer unlock()
	existing, err := readAll(l.path)
	if err != nil {
		return nil, err
	}
	for i := range existing {
		if in.EventID != "" && existing[i].EventID == in.EventID {
			return &existing[i], ErrDuplicate
		}
		if in.IdempotencyKey != "" && existing[i].IdempotencyKey == in.IdempotencyKey {
			return &existing[i], ErrDuplicate
		}
	}
	id := in.EventID
	if id == "" {
		if id, err = NewUUIDv4(); err != nil {
			return nil, err
		}
	}
	recorded := in.RecordedAt
	if recorded == "" {
		recorded = time.Now().UTC().Format(time.RFC3339Nano)
	}
	seq := len(existing) + 1
	gov := 0
	prev := GenesisPrev
	if len(existing) > 0 {
		last := existing[len(existing)-1]
		gov = last.GovernanceRev
		prev = last.EventHash
	}
	if AdvancesGovernance(in.EventType) {
		gov++
	}
	e := Envelope{
		EventID: id, ProjectID: in.ProjectID, Sequence: seq,
		GovernanceRev: gov, EventType: in.EventType, SchemaVersion: SchemaVersion,
		Actor: in.Actor, AgentSessionID: in.AgentSessionID, TaskID: in.TaskID,
		ContextSnapshotID: in.ContextID, IdempotencyKey: in.IdempotencyKey,
		Origin: in.Origin, SourcePath: in.SourcePath, SourceSHA256: in.SourceSHA256,
		RecordedAt: recorded, Payload: payload, PreviousEventHash: prev,
	}
	canonical, err := CanonicalBytes(e)
	if err != nil {
		return nil, err
	}
	e.EventHash = HashOf(canonical)
	line, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	line = append(line, '\n')
	if err := appendFile(l.path, line); err != nil {
		return nil, err
	}
	return &e, nil
}

// Read returns every envelope in order, decoding strictly.
func (l *Ledger) Read() ([]Envelope, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return readAll(l.path)
}

// Head returns the tail sequence and governance revision (0,0 when empty).
func (l *Ledger) Head() (seq, gov int, err error) {
	existing, err := l.Read()
	if err != nil {
		return 0, 0, err
	}
	if len(existing) == 0 {
		return 0, 0, nil
	}
	last := existing[len(existing)-1]
	return last.Sequence, last.GovernanceRev, nil
}

// Summary is the minimal deterministic projection: event count, heads,
// and per-type counts. Domain projections (WP2+) reduce the same way.
type Summary struct {
	Events int
	Head   int
	GovRev int
	ByType map[string]int
}

// Summarize replays the log into a Summary. Replaying twice yields
// identical results; it is the rebuild primitive richer projections use.
func (l *Ledger) Summarize() (Summary, error) {
	existing, err := l.Read()
	if err != nil {
		return Summary{}, err
	}
	s := Summary{ByType: map[string]int{}}
	for i := range existing {
		s.Events++
		s.Head = existing[i].Sequence
		s.GovRev = existing[i].GovernanceRev
		s.ByType[string(existing[i].EventType)]++
	}
	return s, nil
}

// Verify checks envelope validity, dense sequencing, and the full hash
// chain. The first defect fails with its sequence; nothing is skipped or
// repaired.
//
// HONEST LIMITATION (POC scope, F-03 simplified): verification detects
// accidents and byte-level corruption, not a same-UID writer that
// truncates the log or rewrites it with recomputed hashes (the hash
// inputs are public). Local filesystem access is inside the trust
// boundary. External anchoring or signatures remain future work (see
// plans/prompt5.1_plan.md D3, deferred).
func (l *Ledger) Verify() error {
	existing, err := l.Read()
	if err != nil {
		return err
	}
	prev := GenesisPrev
	seen := map[string]bool{}
	for i := range existing {
		e := &existing[i]
		if e.Sequence != i+1 {
			return fmt.Errorf("ledger: sequence break at line %d (want %d, got %d)", i+1, i+1, e.Sequence)
		}
		if e.SchemaVersion != SchemaVersion {
			return fmt.Errorf("ledger: seq %d: unsupported schema %q", e.Sequence, e.SchemaVersion)
		}
		if !validTypes[e.EventType] {
			return fmt.Errorf("ledger: seq %d: unknown type %q", e.Sequence, e.EventType)
		}
		if seen[e.EventID] {
			return fmt.Errorf("ledger: seq %d: duplicate id %s", e.Sequence, e.EventID)
		}
		seen[e.EventID] = true
		if e.PreviousEventHash != prev {
			return fmt.Errorf("ledger: seq %d: chain break", e.Sequence)
		}
		canonical, err := CanonicalBytes(*e)
		if err != nil {
			return err
		}
		if HashOf(canonical) != e.EventHash {
			return fmt.Errorf("ledger: seq %d: hash mismatch (tampered?)", e.Sequence)
		}
		prev = e.EventHash
	}
	return nil
}

func readAll(path string) ([]Envelope, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Envelope
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	line := 0
	for sc.Scan() {
		line++
		raw := sc.Bytes()
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		var e Envelope
		if err := json.Unmarshal(raw, &e); err != nil {
			return nil, fmt.Errorf("ledger: line %d: %w", line, err)
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

// appendFile opens (creating with dir sync on first use), appends one line,
// and syncs before returning. Callers must hold the lock.
func appendFile(path string, line []byte) error {
	first := false
	if _, err := os.Stat(path); os.IsNotExist(err) {
		first = true
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(line); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if first {
		if d, err := os.Open(filepath.Dir(path)); err == nil {
			_ = d.Sync()
			d.Close()
		}
	}
	return nil
}
