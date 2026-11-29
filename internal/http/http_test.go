package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/service"
)

func setup(t *testing.T) (*service.Service, string, http.Handler) {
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
	return svc, token, New(svc, nil).Handler()
}

func do(t *testing.T, h http.Handler, method, path, cred string, body any) (int, map[string]any) {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(raw)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	if cred != "" {
		req.Header.Set("X-Tracker-Credential", cred)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestHealthzOpen(t *testing.T) {
	_, _, h := setup(t)
	if code, _ := do(t, h, "GET", "/healthz", "", nil); code != 200 {
		t.Fatalf("healthz = %d", code)
	}
}

func TestAuthRequired(t *testing.T) {
	_, _, h := setup(t)
	if code, _ := do(t, h, "GET", "/v1/discover", "", nil); code != 401 {
		t.Fatalf("no cred = %d, want 401", code)
	}
	if code, _ := do(t, h, "GET", "/v1/discover", "wrong", nil); code != 401 {
		t.Fatalf("bad cred = %d, want 401", code)
	}
}

func TestRoundTrip(t *testing.T) {
	_, token, h := setup(t)
	code, ses := do(t, h, "POST", "/v1/sessions", token, map[string]string{
		"agent": "a", "project": "demo", "task": "TRK-DEMO-0002", "key": "k1"})
	if code != 200 || ses["id"] == nil {
		t.Fatalf("register = %d %v", code, ses)
	}
	code, ctx := do(t, h, "POST", "/v1/context", token, map[string]string{"project": "demo", "task": "TRK-DEMO-0002"})
	if code != 200 || ctx["task"] != "TRK-DEMO-0002" {
		t.Fatalf("context = %d %v", code, ctx)
	}
	snap, _ := ctx["snapshot"].(map[string]any)["id"].(string)
	if snap == "" {
		t.Fatalf("no snapshot in context: %v", ctx)
	}
	code, rep := do(t, h, "POST", "/v1/reports", token, map[string]any{
		"session": ses["id"], "kind": "progress", "body": "half done", "context": snap, "project": "demo"})
	if code != 200 || rep["id"] == nil {
		t.Fatalf("report = %d %v", code, rep)
	}
	code, denied := do(t, h, "POST", "/v1/reports", token, map[string]any{
		"session": ses["id"], "kind": "progress", "body": "no ctx", "project": "demo"})
	if code != 400 || denied["error"] == nil {
		t.Fatalf("missing context must 400, got %d %v", code, denied)
	}
	code, prm := do(t, h, "POST", "/v1/prompts", token, map[string]string{"project": "demo", "task": "TRK-DEMO-0002", "context": snap})
	if code != 200 || prm["id"] == nil {
		t.Fatalf("prompt = %d %v", code, prm)
	}
	code, _ = do(t, h, "GET", "/v1/discover", token, nil)
	if code != 200 {
		t.Fatalf("discover = %d", code)
	}
	code, _ = do(t, h, "GET", "/v1/evidence?project=demo", token, nil)
	if code != 200 {
		t.Fatalf("evidence = %d", code)
	}
	code, _ = do(t, h, "GET", "/v1/assessment?project=demo", token, nil)
	if code != 400 {
		t.Fatalf("missing assessment should 400, got %d", code)
	}
	code, _ = do(t, h, "GET", "/v1/baselines?project=demo", token, nil)
	if code != 200 {
		t.Fatalf("baselines = %d", code)
	}
	code, _ = do(t, h, "GET", "/v1/baseline?project=demo&version=v1", token, nil)
	if code != 200 {
		t.Fatalf("baseline = %d", code)
	}
	code, _ = do(t, h, "GET", "/v1/activity?project=demo", token, nil)
	if code != 200 {
		t.Fatalf("activity = %d", code)
	}
	code, _ = do(t, h, "GET", "/v1/prompts", token, nil)
	if code != 200 {
		t.Fatalf("prompts = %d", code)
	}
}

// TestScopeAmendmentCLIOnly pins the POC protocol contract: HTTP accepts
// note-only scope proposals; a submitted `amendment` payload is NOT
// honored (structured amendments are CLI-only by explicit contract,
// F-08 deferred alternative — not an accidental gap).
func TestScopeAmendmentCLIOnly(t *testing.T) {
	svc, token, h := setup(t)
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := svc.GetContext("demo", "TRK-DEMO-0002")
	if err != nil {
		t.Fatal(err)
	}
	code, body := do(t, h, "POST", "/v1/scope", token, map[string]any{
		"session": ses.ID, "project": "demo", "body": "note",
		"context":   ctx.Snapshot.ID,
		"amendment": map[string]any{"kind": "criteria", "task": "TRK-DEMO-0002", "criteria": []string{"X"}},
	})
	if code != 200 {
		t.Fatalf("note proposal = %d %v", code, body)
	}
	reps, err := svc.Reports("demo", ses.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reps) != 1 {
		t.Fatalf("reports = %+v", reps)
	}
	l, err := ledger.Open(svc.Root()+"/plans/ledger", "demo")
	if err != nil {
		t.Fatal(err)
	}
	events, err := l.Read()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.EventType != "ScopeChangeProposed" {
			continue
		}
		var pl struct {
			Amendment json.RawMessage `json:"amendment"`
		}
		if err := json.Unmarshal(e.Payload, &pl); err != nil {
			t.Fatal(err)
		}
		if len(pl.Amendment) != 0 {
			t.Fatalf("HTTP must not store amendments: %s", pl.Amendment)
		}
	}
}
