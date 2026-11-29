package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/PithomLabs/tracker/internal/git"
)

func jsonUnmarshal(raw []byte, v any) error { return json.Unmarshal(raw, v) }

// ReleaseBinding is the external artifact binding (plan4 B-A): the
// framework envelope shape plus the GEA dist digest. MiniappSpec stays
// untouched; verification recomputes every digest from local artifacts.
type ReleaseBinding struct {
	Miniapp  string `json:"miniapp"`
	Envelope struct {
		Manifest       string `json:"manifest"`
		Implementation string `json:"implementation"`
		Build          string `json:"build"`
		SourceRevision string `json:"source_revision"`
		Artifact       string `json:"artifact"`
	} `json:"envelope"`
	WebDist string `json:"webDist"`
}

// WriteRelease computes digests for the current tree and writes
// tracker-release.json. binaryPath is the built tracker binary.
func (s *Service) WriteRelease(binaryPath string) (*ReleaseBinding, error) {
	manifestDigest, err := HashFile(filepath.Join(s.Root(), "miniapp.json"))
	if err != nil {
		return nil, err
	}
	artifactDigest, err := HashFile(binaryPath)
	if err != nil {
		return nil, err
	}
	webDigest, err := hashTree(filepath.Join(s.Root(), "internal", "web", "dist"))
	if err != nil {
		return nil, err
	}
	rev := sourceRevision(s.Root())
	b := &ReleaseBinding{Miniapp: manifestIdentity(s.Root())}
	b.Envelope.Manifest = manifestDigest
	b.Envelope.Implementation = "tracker-adapter-0.1.0"
	b.Envelope.Build = "tracker-" + time.Now().UTC().Format("20060102") + "-" + shortDigest(artifactDigest)
	b.Envelope.SourceRevision = rev
	b.Envelope.Artifact = artifactDigest
	b.WebDist = webDigest
	if err := s.Store.WriteJSON("tracker-release.json", b); err != nil {
		return nil, err
	}
	rec := map[string]any{"written_at": time.Now().UTC(), "binding": b}
	tok := make([]byte, 4)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	_ = s.Store.WriteJSON(fmt.Sprintf("plans/records/release-%s-%s.json", time.Now().UTC().Format("20060102-150405"), hex.EncodeToString(tok)), rec)
	return b, nil
}

// VerifyResult is one artifact check outcome.
type VerifyResult struct {
	Artifact string `json:"artifact"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	OK       bool   `json:"ok"`
}

// VerifyRelease recomputes digests and compares against tracker-release.json.
func (s *Service) VerifyRelease(binaryPath string) ([]VerifyResult, error) {
	var b ReleaseBinding
	if err := s.Store.ReadJSON("tracker-release.json", &b); err != nil {
		return nil, fmt.Errorf("release binding: %w", err)
	}
	manifestDigest, err := HashFile(filepath.Join(s.Root(), "miniapp.json"))
	if err != nil {
		return nil, err
	}
	artifactDigest, err := HashFile(binaryPath)
	if err != nil {
		return nil, err
	}
	webDigest, err := hashTree(filepath.Join(s.Root(), "internal", "web", "dist"))
	if err != nil {
		return nil, err
	}
	results := []VerifyResult{
		check("miniapp.json", b.Envelope.Manifest, manifestDigest),
		check("binary", b.Envelope.Artifact, artifactDigest),
		check("web-dist", b.WebDist, webDigest),
	}
	return results, nil
}

func check(name, expected, actual string) VerifyResult {
	return VerifyResult{Artifact: name, Expected: expected, Actual: actual, OK: expected == actual}
}

func shortDigest(d string) string {
	d = trimPrefixSHA(d)
	if len(d) > 12 {
		return d[:12]
	}
	return d
}

func trimPrefixSHA(d string) string {
	if len(d) > 7 && d[:7] == "sha256:" {
		return d[7:]
	}
	return d
}

// hashTree digests a directory tree: sorted relative paths + contents.
func hashTree(root string) (string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, rel := range paths {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", rel, len(raw))
		h.Write(raw)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

func manifestIdentity(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, "miniapp.json"))
	if err != nil {
		return "unknown"
	}
	var m struct {
		ID      string `json:"id"`
		Version string `json:"version"`
	}
	if err := jsonUnmarshal(raw, &m); err != nil || m.ID == "" {
		return "unknown"
	}
	return m.ID + "@" + m.Version
}

func sourceRevision(root string) string {
	// Best effort; tracker may have no commits (working tree is the deliverable).
	if head, err := git.HEAD(root); err == nil {
		return head
	}
	return "uncommitted"
}
