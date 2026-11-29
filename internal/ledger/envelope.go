package ledger

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// SchemaVersion is the only envelope schema this build writes (v1).
const SchemaVersion = "v1"

// GenesisPrev is the previous_event_hash of sequence 1.
const GenesisPrev = "genesis"

// Actor identities.
const (
	ActorTracker = "tracker"
	ActorOwner   = "owner"
	ActorAgent   = "agent"
)

// Envelope is one ledger record. FIELD ORDER IS PINNED: canonical bytes
// are the struct marshaled in declaration order (see canonical.go), and
// golden tests fail on any reordering. Never add map fields.
type Envelope struct {
	EventID           string          `json:"event_id"`
	ProjectID         string          `json:"project_id"`
	Sequence          int             `json:"sequence"`
	GovernanceRev     int             `json:"governance_revision"`
	EventType         EventType       `json:"event_type"`
	SchemaVersion     string          `json:"schema_version"`
	Actor             string          `json:"actor"`
	AgentSessionID    string          `json:"agent_session_id,omitempty"`
	TaskID            string          `json:"task_id,omitempty"`
	ContextSnapshotID string          `json:"context_snapshot_id,omitempty"`
	IdempotencyKey    string          `json:"idempotency_key,omitempty"`
	Origin            string          `json:"origin"`
	SourcePath        string          `json:"source_path,omitempty"`
	SourceSHA256      string          `json:"source_sha256,omitempty"`
	RecordedAt        string          `json:"recorded_at"`
	Payload           json.RawMessage `json:"payload"`
	PreviousEventHash string          `json:"previous_event_hash"`
	EventHash         string          `json:"event_hash"`
}

// DeterministicID derives a stable event ID from content parts, for
// idempotent establishment events and genesis imports.
func DeterministicID(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return "evt-" + hex.EncodeToString(sum[:])[:32]
}

// NewUUIDv4 returns a random 128-bit UUID in standard hex form (no deps).
func NewUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	hexed := hex.EncodeToString(b[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexed[0:8], hexed[8:12], hexed[12:16], hexed[16:20], hexed[20:32]), nil
}

// CanonicalBytes serializes the envelope WITHOUT its own hash, in pinned
// field order, for hashing and golden tests.
func CanonicalBytes(e Envelope) ([]byte, error) {
	e.EventHash = ""
	return json.Marshal(e)
}

// HashOf computes the content digest for canonical bytes.
func HashOf(canonical []byte) string {
	sum := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(sum[:])
}
