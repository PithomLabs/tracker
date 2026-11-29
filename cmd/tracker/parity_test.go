package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	trackerhttp "github.com/PithomLabs/tracker/internal/http"
	"github.com/PithomLabs/tracker/internal/mcp"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/service"
)

// TestQueueParity runs one scripted cycle, then fetches the queue through
// the service, HTTP, MCP adapter, and CLI paths asserting byte-identical
// payloads (adapters serialize only).
func TestQueueParity(t *testing.T) {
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
	if err := svc.ApproveBaseline("demo", "v1", ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "approve-baseline", "demo", "v1", ""))); err != nil {
		t.Fatal(err)
	}
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := svc.GetContext("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(service.ReportInput{Project: "demo", Session: ses.ID,
		Kind: domain.ReportProgress, Body: "half", ContextID: ctx.Snapshot.ID}); err != nil {
		t.Fatal(err)
	}
	want, err := json.MarshalIndent(mustQueue(t, svc), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	// HTTP path.
	srv := httptest.NewServer(trackerhttp.New(svc, nil).Handler())
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/v1/queue?project=demo", nil)
	req.Header.Set("X-Tracker-Credential", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	gotHTTP, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var httpNorm, wantNorm any
	json.Unmarshal(gotHTTP, &httpNorm)
	json.Unmarshal(want, &wantNorm)
	if canon(httpNorm) != canon(wantNorm) {
		t.Fatalf("http differs:\n%s\nvs\n%s", gotHTTP, want)
	}
	// MCP adapter path.
	mq, err := mcp.NewAdapter(svc).GetQueue(token, "demo")
	if err != nil {
		t.Fatal(err)
	}
	mraw, _ := json.Marshal(mq)
	var mcpNorm any
	json.Unmarshal(mraw, &mcpNorm)
	if canon(mcpNorm) != canon(wantNorm) {
		t.Fatal("mcp differs")
	}
	// CLI path (captured stdout).
	currentCred = token
	defer func() { currentCred = "" }()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	runErr := runQueue(root, []string{"--project", "demo", "--format", "json"})
	w.Close()
	os.Stdout = old
	if runErr != nil {
		t.Fatal(runErr)
	}
	gotCLI, _ := io.ReadAll(r)
	var cliNorm any
	json.Unmarshal(bytes.TrimSpace(gotCLI), &cliNorm)
	if canon(cliNorm) != canon(wantNorm) {
		t.Fatalf("cli differs:\n%s", gotCLI)
	}
}

func mustQueue(t *testing.T, svc *service.Service) *service.QueueResult {
	t.Helper()
	q, err := svc.Queue("demo")
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func canon(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
