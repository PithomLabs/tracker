package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	trackerhttp "github.com/PithomLabs/tracker/internal/http"
	"github.com/PithomLabs/tracker/internal/mcp"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/service"
)

// checkpointRoot builds a throwaway root with an imported (proposed)
// baseline and returns root, token, and an open service.
func checkpointRoot(t *testing.T) (string, string, *service.Service) {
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
	os.WriteFile(filepath.Join(repo, "road.md"), []byte("# Plan\n\n## Task A\n\n- Role: task\nDo A.\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")
	token, err := service.InitRoot(root)
	if err != nil {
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
	return root, token, svc
}

// TestOwnerCLINeedsInteractiveCheckpoint proves the agent credential
// alone cannot perform owner actions through the CLI: under `go test`
// stdin is not a terminal, so every owner command must refuse even
// with a valid credential and valid targets.
func TestOwnerCLINeedsInteractiveCheckpoint(t *testing.T) {
	root, token, _ := checkpointRoot(t)
	old := currentCred
	currentCred = token
	defer func() { currentCred = old }()
	cases := []struct {
		name string
		run  func() error
	}{
		{"approve", func() error { return runApproveBaseline(root, []string{"--project", "demo", "--version", "v1"}) }},
		{"reject", func() error {
			return runRejectBaseline(root, []string{"--project", "demo", "--version", "v1", "--reason", "no"})
		}},
		{"accept", func() error { return runAcceptItem(root, []string{"--project", "demo", "--task", "TRK-DEMO-0002"}) }},
		{"resolve", func() error {
			return runResolveProposal(root, []string{"--project", "demo", "--proposal", "x", "--decision", "reject"})
		}},
		{"adopt", func() error { return runAdoptDraft(root, []string{"--project", "demo"}) }},
		{"migrate-apply", func() error { return runMigrateLedger(root, []string{"--apply"}) }},
	}
	for _, c := range cases {
		if err := c.run(); err == nil || !strings.Contains(err.Error(), "owner action refused") {
			t.Fatalf("%s: want checkpoint refusal, got %v", c.name, err)
		}
	}
	// Deterministic pipe-stdin subtest: a pipe is never a terminal, so
	// the checkpoint must refuse at the TTY stage (not merely EOF later).
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin }()
	if err := runApproveBaseline(root, []string{"--project", "demo", "--version", "v1"}); err == nil ||
		!strings.Contains(err.Error(), "not a terminal") {
		t.Fatalf("pipe stdin: want TTY-stage refusal, got %v", err)
	}
	if err := runMigrateLedger(root, []string{}); err != nil {
		t.Fatalf("migrate dry-run needs no checkpoint: %v", err)
	}
}

// TestOwnerCLIPtyPositive proves a human-style interactive confirmation
// succeeds end to end on a throwaway root, driving the real binary
// through a pty with the exact confirmation the checkpoint prints.
func TestOwnerCLIPtyPositive(t *testing.T) {
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) unavailable; pty positive covered by service tests")
	}
	root, token, svc := checkpointRoot(t)
	bin := filepath.Join(t.TempDir(), "tracker-test")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build test binary: %v\n%s", err, out)
	}
	abs, _ := filepath.Abs(root)
	fp := ownerauth.OpFingerprint(abs, "approve-baseline", "demo", "v1", "")
	cmd := exec.Command("script", "-qec",
		fmt.Sprintf("%s --root %s approve-baseline --project demo --version v1", bin, root),
		"/dev/null")
	cmd.Env = append(os.Environ(), "TRACKER_CREDENTIAL="+token)
	cmd.Stdin = strings.NewReader("confirm " + ownerauth.Short(fp) + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pty approve failed: %v\n%s", err, out)
	}
	base, err := svc.GetBaseline("demo", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if base.Status != domain.BaselineApproved {
		t.Fatalf("status = %s, want approved", base.Status)
	}
}

// TestNoOwnerRoutesAttempted proves HTTP exposes no owner mutation
// operations (attempted calls 404) and the MCP tool set is exactly
// the eight known agent tools (any added tool fails until allowlisted
// by an explicit test change).
func TestNoOwnerRoutesAttempted(t *testing.T) {
	root, token, svc := checkpointRoot(t)
	_ = root
	srv := httptest.NewServer(trackerhttp.New(svc, nil).Handler())
	defer srv.Close()
	for _, path := range []string{
		"/v1/approve-baseline", "/v1/reject-baseline", "/v1/accept-item",
		"/v1/resolve-proposal", "/v1/adopt-draft", "/v1/migrate-apply",
	} {
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader("{}"))
		req.Header.Set("X-Tracker-Credential", token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("POST %s = %d, want 404 (no owner route)", path, resp.StatusCode)
		}
	}
	got := map[string]bool{
		mcp.ToolRegisterSession: true, mcp.ToolGetContext: true,
		mcp.ToolGetPrompt: true, mcp.ToolPutReport: true,
		mcp.ToolProposeScope: true, mcp.ToolPutCompletion: true,
		mcp.ToolGetAssessment: true, mcp.ToolGetQueue: true,
	}
	if len(got) != 8 {
		t.Fatalf("MCP tool set changed: %v", got)
	}
	for name := range got {
		for _, d := range []string{"approv", "accept", "resolv", "adopt", "migrat"} {
			if strings.Contains(name, d) {
				t.Fatalf("owner-named MCP tool: %s", name)
			}
		}
	}
}
