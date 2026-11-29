package service

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ownerauth"
)

// maintFixture builds a throwaway root with project demo fully populated
// (manifest, approved v1, session, context, prompt, report, assessment)
// plus a second untouched project "other" (manifest only).
func maintFixture(t *testing.T) (*Service, string) {
	t.Helper()
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n- Acceptance: done.\n")
	setupProject(t, root, "other", "# Other\n\n## Task O\n\n- Role: task\nBody.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	setupPolicy(t, svc)
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	if _, err := svc.GetPrompt("demo", "TRK-DEMO-0002", ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: domain.ReportProgress, Body: "work", ContextID: ctx}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Assess("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Rebuild("demo"); err != nil {
		t.Fatal(err)
	}
	return svc, root
}

func TestProjectStateFilesExact(t *testing.T) {
	svc, _ := maintFixture(t)
	files, err := svc.ProjectStateFiles("demo")
	if err != nil {
		t.Fatal(err)
	}
	joined := "\n" + strings.Join(files, "\n") + "\n"
	for _, want := range []string{
		"plans/projects/demo.json",
		"plans/baselines/demo/v1.json",
		"plans/ledger/demo.jsonl",
		"plans/assessments/demo/",
		"plans/contexts/ctx-",
		"plans/prompts/prm-",
		"plans/projections/demo/",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %s in %v", want, files)
		}
	}
	for _, f := range files {
		if strings.Contains(f, "other") {
			t.Fatalf("leaked other-project file: %s", f)
		}
		if strings.HasSuffix(f, ".lock") {
			t.Fatalf("lock file must be excluded: %s", f)
		}
	}
	if _, err := svc.ProjectStateFiles("nope"); err == nil {
		t.Fatal("unknown project must fail")
	}
	for _, bad := range []string{"", ".", "..", "a/b", `a\b`, "a..b", "../x"} {
		if _, err := svc.ProjectStateFiles(bad); err == nil {
			t.Fatalf("name %q must fail", bad)
		}
	}
}

func TestBackupProjectRoundTrip(t *testing.T) {
	svc, root := maintFixture(t)
	dest := t.TempDir()
	arch, err := svc.BackupProject("demo", dest)
	if err != nil {
		t.Fatal(err)
	}
	// Extract and compare byte-for-byte against live files.
	fh, err := os.Open(arch)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	gz, err := gzip.NewReader(fh)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var names []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, hdr.Name)
		if hdr.Name == "manifest.json" {
			continue
		}
		raw, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		live, err := os.ReadFile(filepath.Join(root, hdr.Name))
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != string(live) {
			t.Fatalf("bytes differ: %s", hdr.Name)
		}
	}
	if len(names) == 0 {
		t.Fatal("empty archive")
	}
	raw, err := os.ReadFile(arch)
	if err != nil {
		t.Fatal(err)
	}
	cred, err := os.ReadFile(filepath.Join(root, ".tracker", "credential"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), strings.TrimSpace(string(cred))) {
		t.Fatal("credential bytes must never enter a backup")
	}
}

func resetGrantFor(svc *Service, project string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "reset-project", project, "", ""))
}

func TestResetProject(t *testing.T) {
	svc, root := maintFixture(t)
	before, err := svc.ProjectStateFiles("demo")
	if err != nil || len(before) == 0 {
		t.Fatalf("fixture empty: %v", before)
	}
	dest := t.TempDir()
	rep, err := svc.ResetProject("demo", dest, true, resetGrantFor(svc, "demo"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(rep.Backup); err != nil {
		t.Fatalf("backup artifact missing: %v", err)
	}
	if len(rep.Leftovers) != 0 {
		t.Fatalf("leftovers: %v", rep.Leftovers)
	}
	for _, rel := range before {
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("survived reset: %s", rel)
		}
	}
	// Sibling project byte-identical (manifest still there, untouched).
	if !svc.Store.Exists("plans/projects/other.json") {
		t.Fatal("sibling project damaged")
	}
	// Lock file intentionally left in place (stable-inode invariant).
	if !svc.Store.Exists("plans/ledger/demo.lock") {
		t.Fatal("lock file must be left in place")
	}
	if _, err := svc.ProjectStateFiles("demo"); err == nil {
		t.Fatal("re-enumeration after reset must fail")
	}
}

func TestResetRequiresGrantAndAck(t *testing.T) {
	svc, _ := maintFixture(t)
	dest := t.TempDir()
	if _, err := svc.ResetProject("demo", dest, true, ownerauth.Grant{}); err == nil {
		t.Fatal("zero grant must fail")
	}
	other := ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "reset-project", "other", "", ""))
	if _, err := svc.ResetProject("demo", dest, true, other); err == nil {
		t.Fatal("foreign-project grant must fail")
	}
	// demo holds a native approval: acknowledgment required.
	if _, err := svc.ResetProject("demo", dest, false, resetGrantFor(svc, "demo")); err == nil {
		t.Fatal("owner history without ack must fail")
	}
	// Proposed-only project (no native owner events) resets with ack=false.
	root2 := t.TempDir()
	if _, err := InitRoot(root2); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root2, "plain", "# P\n\n## T\n\n- Role: task\nB.\n")
	svc2, err := Open(root2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc2.ImportRoadmap("plain"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc2.ResetProject("plain", t.TempDir(), false,
		ownerauth.TestGrant(ownerauth.OpFingerprint(svc2.Root(), "reset-project", "plain", "", ""))); err != nil {
		t.Fatalf("clean reset must succeed: %v", err)
	}
}
