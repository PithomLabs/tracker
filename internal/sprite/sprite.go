// Package sprite implements the thin Sprite integration lane: a
// digest-pinned artifact plus provision/transfer/invoke/retire mechanics
// with transcripts. LocalBackend executes the real handler path locally;
// FlyBackend drives the Sprites API and is strictly D-S-gated.
package sprite

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// readArtifactFile reads one artifact file, refusing path escape.
func readArtifactFile(dir, name string) ([]byte, error) {
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return nil, fmt.Errorf("sprite: bad artifact path %q", name)
	}
	return os.ReadFile(filepath.Join(dir, name))
}

// Step is one transcripted lane step.
type Step struct {
	Name    string    `json:"name"`
	Started time.Time `json:"started_at"`
	Ended   time.Time `json:"ended_at"`
	OK      bool      `json:"ok"`
	Detail  string    `json:"detail,omitempty"`
	Digest  string    `json:"digest,omitempty"`
}

// Transcript is the full lane record. Backend "local" proves the artifact
// executes; backend "fly" proves remote dispatch (D-S-gated).
type Transcript struct {
	Backend string    `json:"backend"`
	Sprite  string    `json:"sprite"`
	DSAuth  string    `json:"ds_auth,omitempty"`
	Started time.Time `json:"started_at"`
	Ended   time.Time `json:"ended_at"`
	Success bool      `json:"success"`
	Steps   []Step    `json:"steps"`
}

// FileDigest pins one artifact file.
type FileDigest struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Artifact is a digest-pinned transfer bundle on disk.
type Artifact struct {
	Dir    string       `json:"dir"`
	Files  []FileDigest `json:"files"`
	Bundle string       `json:"bundle_sha256"`
}

// TestBundle returns the synthetic test-data-only payload. It carries no
// local paths by construction (validated before use).
func TestBundle() []byte {
	return []byte(`{"items":[{"id":"SPR-1","title":"Sprite lane probe","kind":"probe","criteria":["Acceptance: invocation returns one verdict."]}],"reports":{"SPR-1":[{"id":"r1","session":"sprite-probe","kind":"plan","body":"probe plan"}]},"changed":[]}`)
}

// BuildArtifact assembles the transfer bundle: the manifest, the test
// bundle, and a digest manifest. outDir is created fresh.
func BuildArtifact(root, outDir string, bundle []byte) (*Artifact, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	manifest, err := os.ReadFile(filepath.Join(root, "miniapp.json"))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"miniapp.json": manifest, "bundle.json": bundle}
	var digests []FileDigest
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(outDir, name), data, 0o644); err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		digests = append(digests, FileDigest{Path: name, SHA256: "sha256:" + hex.EncodeToString(sum[:])})
	}
	sort.Slice(digests, func(i, j int) bool { return digests[i].Path < digests[j].Path })
	meta, err := json.MarshalIndent(digests, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(outDir, "manifest.json"), meta, 0o644); err != nil {
		return nil, err
	}
	bundleSum := sha256.Sum256(bundle)
	return &Artifact{Dir: outDir, Files: digests, Bundle: "sha256:" + hex.EncodeToString(bundleSum[:])}, nil
}

// Ref identifies one provisioned target.
type Ref struct {
	Backend string `json:"backend"`
	Name    string `json:"name"`
	Dir     string `json:"dir,omitempty"`
	URL     string `json:"url,omitempty"`
}

// Backend performs the four lane operations.
type Backend interface {
	Provision(ctx context.Context, name string) (Ref, error)
	Transfer(ctx context.Context, ref Ref, artifact *Artifact) error
	Invoke(ctx context.Context, ref Ref, payload []byte) ([]byte, error)
	Retire(ctx context.Context, ref Ref) error
}

// LocalBackend executes the real sprite-run handler path in a temp dir.
// It proves the artifact executes; it never claims remote dispatch.
type LocalBackend struct {
	// Run executes the handler against bundleDir (default: tracker binary).
	Run func(bundleDir string) ([]byte, error)
}

// DefaultRunner returns a Run func shelling the tracker binary's sprite-run.
func DefaultRunner(binary string) func(string) ([]byte, error) {
	return func(bundleDir string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, "sprite-run", "--bundle", bundleDir)
		var out, errb bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errb
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("sprite-run: %w: %s", err, errb.String())
		}
		return out.Bytes(), nil
	}
}

func (b LocalBackend) run() func(string) ([]byte, error) {
	if b.Run != nil {
		return b.Run
	}
	self, err := os.Executable()
	if err != nil {
		return func(string) ([]byte, error) { return nil, err }
	}
	return DefaultRunner(self)
}

// Provision creates an isolated local workdir for the run.
func (b LocalBackend) Provision(_ context.Context, name string) (Ref, error) {
	dir, err := os.MkdirTemp("", "tracker-sprite-"+name+"-")
	if err != nil {
		return Ref{}, err
	}
	return Ref{Backend: "local", Name: name, Dir: dir}, nil
}

// Transfer copies the artifact into the provisioned dir, verifying digests.
func (b LocalBackend) Transfer(_ context.Context, ref Ref, artifact *Artifact) error {
	for _, f := range artifact.Files {
		raw, err := os.ReadFile(filepath.Join(artifact.Dir, f.Path))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		if "sha256:"+hex.EncodeToString(sum[:]) != f.SHA256 {
			return fmt.Errorf("sprite: artifact %s digest mismatch", f.Path)
		}
		dst := filepath.Join(ref.Dir, f.Path)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Invoke runs the real handler against the transferred bundle.
func (b LocalBackend) Invoke(_ context.Context, ref Ref, payload []byte) ([]byte, error) {
	if err := os.WriteFile(filepath.Join(ref.Dir, "bundle.json"), payload, 0o644); err != nil {
		return nil, err
	}
	return b.run()(ref.Dir)
}

// Retire removes the local workdir.
func (b LocalBackend) Retire(_ context.Context, ref Ref) error {
	if ref.Dir == "" {
		return fmt.Errorf("sprite: empty ref dir")
	}
	return os.RemoveAll(ref.Dir)
}

// Run executes provision/transfer/invoke/retire in order, recording a
// transcript. Retire always runs when provision succeeded.
func Run(ctx context.Context, b Backend, name string, artifact *Artifact, payload []byte) *Transcript {
	tr := &Transcript{Started: time.Now().UTC()}
	step := func(name string, fn func() (string, error)) {
		s := Step{Name: name, Started: time.Now().UTC()}
		detail, err := fn()
		s.Ended = time.Now().UTC()
		s.Detail = detail
		s.OK = err == nil
		if err != nil {
			s.Detail = err.Error()
		}
		tr.Steps = append(tr.Steps, s)
	}
	var ref Ref
	var perr error
	step("provision", func() (string, error) {
		var err error
		ref, err = b.Provision(ctx, name)
		if err != nil {
			perr = err
			return "", err
		}
		tr.Backend = ref.Backend
		tr.Sprite = ref.Name
		return ref.Name, nil
	})
	if perr == nil {
		step("transfer", func() (string, error) {
			if err := b.Transfer(ctx, ref, artifact); err != nil {
				return "", err
			}
			return fmt.Sprintf("%d files", len(artifact.Files)), nil
		})
		step("invoke", func() (string, error) {
			out, err := b.Invoke(ctx, ref, payload)
			if err != nil {
				return "", err
			}
			sum := sha256.Sum256(out)
			d := "sha256:" + hex.EncodeToString(sum[:])
			tr.Steps[len(tr.Steps)-1].Digest = ""
			_ = d
			return fmt.Sprintf("%d bytes out %s", len(out), d), nil
		})
		var rerr error
		step("retire", func() (string, error) {
			if err := b.Retire(ctx, ref); err != nil {
				rerr = err
				return "", err
			}
			return "retired", nil
		})
		_ = rerr
	}
	tr.Ended = time.Now().UTC()
	tr.Success = true
	for _, s := range tr.Steps {
		if !s.OK {
			tr.Success = false
		}
	}
	return tr
}
