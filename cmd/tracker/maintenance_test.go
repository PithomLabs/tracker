package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	trackerhttp "github.com/PithomLabs/tracker/internal/http"
	"github.com/PithomLabs/tracker/internal/ownerauth"
)

// TestBackupNonInteractive proves backup needs no checkpoint: it is
// read-only and runs fine without a terminal.
func TestBackupNonInteractive(t *testing.T) {
	root, token, _ := checkpointRoot(t)
	old := currentCred
	currentCred = token
	defer func() { currentCred = old }()
	dest := t.TempDir()
	if err := runBackup(root, []string{"--project", "demo", "--out", dest}); err != nil {
		t.Fatalf("backup: %v", err)
	}
	ents, err := os.ReadDir(dest)
	if err != nil || len(ents) != 1 || !strings.HasSuffix(ents[0].Name(), ".tar.gz") {
		t.Fatalf("archive missing: %v %v", ents, err)
	}
}

// TestResetRefusesNonTTY proves reset fails closed without a terminal
// and leaves all state intact.
func TestResetRefusesNonTTY(t *testing.T) {
	root, token, svc := checkpointRoot(t)
	old := currentCred
	currentCred = token
	defer func() { currentCred = old }()
	if err := runReset(root, []string{"--project", "demo"}); err == nil ||
		!strings.Contains(err.Error(), "owner action refused") {
		t.Fatalf("want checkpoint refusal, got %v", err)
	}
	if !svc.Store.Exists("plans/projects/demo.json") {
		t.Fatal("refused reset must not touch state")
	}
}

// TestResetPtyFull drives the real binary through a pty answering all
// three typed confirmations (fingerprint, project name, owner-history
// danger phrase) on a throwaway owned-history root.
func TestResetPtyFull(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	root, token, svc := checkpointRoot(t)
	if err := svc.ApproveBaseline("demo", "v1", ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "approve-baseline", "demo", "v1", ""))); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "tracker-test")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build test binary: %v\n%s", err, out)
	}
	helper, err := filepath.Abs(filepath.Join("..", "..", "plans", "execution", "pty-confirm.py"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(helper); err != nil {
		t.Skip("pty helper not in tree")
	}
	cmd := exec.Command("python3", helper, bin, "--root", root, "reset", "--project", "demo")
	cmd.Env = append(os.Environ(), "TRACKER_CREDENTIAL="+token)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pty reset failed: %v\n%s", err, out)
	}
	if svc.Store.Exists("plans/projects/demo.json") {
		t.Fatal("manifest must be gone")
	}
	if svc.Store.Exists("plans/ledger/demo.jsonl") {
		t.Fatal("ledger must be gone")
	}
	recs, err := svc.Store.List("plans/records", ".tar.gz")
	if err != nil || len(recs) != 1 {
		t.Fatalf("backup artifact missing: %v %v", recs, err)
	}
}

func TestUpdateSourcesRefusesNonTTY(t *testing.T) {
	root, token, _ := checkpointRoot(t)
	old := currentCred
	currentCred = token
	defer func() { currentCred = old }()
	if err := runUpdateSources(root, []string{"--project", "demo", "--sources", "r:road.md"}); err == nil ||
		!strings.Contains(err.Error(), "owner action refused") {
		t.Fatalf("want checkpoint refusal, got %v", err)
	}
}

func TestUpdateSourcesPtyFull(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	root, token, svc := checkpointRoot(t)
	p, err := svc.GetProject("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Repos[0].Path, "road2.md"), []byte("# Plan Two\n\n## Task Uno\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "tracker-test")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build test binary: %v\n%s", err, out)
	}
	helper, err := filepath.Abs(filepath.Join("..", "..", "plans", "execution", "pty-confirm.py"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(helper); err != nil {
		t.Skip("pty helper not in tree")
	}
	cmd := exec.Command("python3", helper, bin, "--root", root, "update-sources", "--project", "demo", "--sources", "r:road2.md")
	cmd.Env = append(os.Environ(), "TRACKER_CREDENTIAL="+token)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pty update-sources failed: %v\n%s", err, out)
	}
	p, err = svc.GetProject("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.RoadmapSources) != 1 || p.RoadmapSources[0].Path != "r:road2.md" {
		t.Fatalf("manifest = %+v", p.RoadmapSources)
	}
}

func TestNoSourceUpdateRoutes(t *testing.T) {
	_, token, svc := checkpointRoot(t)
	srv := httptest.NewServer(trackerhttp.New(svc, nil).Handler())
	defer srv.Close()
	for _, path := range []string{"/v1/update-sources", "/v1/sources"} {
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader("{}"))
		req.Header.Set("X-Tracker-Credential", token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("POST %s = %d, want 404", path, resp.StatusCode)
		}
	}
}
