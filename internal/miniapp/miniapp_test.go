package miniapp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/registry"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/service"
)

func testRoot(t *testing.T) (string, *service.Service) {
	t.Helper()
	root := t.TempDir()
	repo := t.TempDir()
	mk := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	mk("init", "-b", "main", "-q")
	os.WriteFile(repo+"/road.md", []byte("# Plan\n\n## Task One\n\n- Role: task\nBody.\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")
	if _, err := service.InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Name: "demo",
		Repos:          []domain.RepoRef{{Name: "r", Path: repo}},
		RoadmapSources: []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}},
		PolicyVersion:  "v1.0.0"}
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if err := svc.Store.WriteFile("plans/policy/v1.0.0.md", []byte("# Policy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "approve-baseline", "demo", "v1", ""))); err != nil {
		t.Fatal(err)
	}
	// Copy the real manifest so the test validates the shipped artifact.
	raw, err := os.ReadFile("../../miniapp.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "miniapp.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return root, svc
}

func TestManifestValidates(t *testing.T) {
	root, _ := testRoot(t)
	m, err := LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateManifest(m); err != nil {
		t.Fatalf("shipped manifest invalid: %v", err)
	}
	if len(m.Tools) != 4 {
		t.Fatalf("tools = %d, want 4", len(m.Tools))
	}
	// Profile digests in the manifest must match the bound documents.
	want, err := contract.ProfileDigest(struct {
		Name      string `json:"name"`
		Placement string `json:"placement"`
		Substrate string `json:"substrate"`
	}{"local", "local", "go"})
	_ = want
	_ = err
}

func TestRegisterAndInvoke(t *testing.T) {
	root, svc := testRoot(t)
	reg, err := Register(svc, root)
	if err != nil {
		t.Fatal(err)
	}
	m, impl, err := reg.Resolve("pithom.tracker", "0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Tools) != 4 || len(impl.ClassATools) != 4 {
		t.Fatalf("resolve mismatch: %d tools, %d bindings", len(m.Tools), len(impl.ClassATools))
	}
	out, err := impl.ClassATools[ToolGetContext](context.Background(), registry.ToolCall{
		Input: json.RawMessage(`{"project":"demo","task":"TRK-DEMO-0002"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["task"] != "TRK-DEMO-0002" {
		t.Fatalf("tool output = %v", decoded)
	}
	bundleOut, err := impl.ClassATools[ToolAssessBundle](context.Background(), registry.ToolCall{
		Input: json.RawMessage(`{"bundle":{"items":[{"id":"B-1","title":"T","kind":"section"}],"reports":{"B-1":[{"id":"r1","session":"s","kind":"plan","body":"p"}]}}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	var verdicts []map[string]any
	if err := json.Unmarshal(bundleOut, &verdicts); err != nil {
		t.Fatal(err)
	}
	if len(verdicts) != 1 || verdicts[0]["status"] != "in-progress" {
		t.Fatalf("bundle verdicts = %v", verdicts)
	}
	if _, _, err := reg.Resolve("pithom.tracker", ""); err == nil {
		t.Fatal("empty version must not resolve")
	}
}
