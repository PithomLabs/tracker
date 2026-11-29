package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

// verifyFixture builds a throwaway root with a git repo, a two-task
// roadmap, approved v1, and the given test commands. It returns the
// service, repo path, and approved baseline.
func verifyFixture(t *testing.T, cmds []domain.TestCommand) (*Service, string) {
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
	os.WriteFile(filepath.Join(repo, "road.md"), []byte("# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n## Task Two\n\n- Role: task\nBody.\n"), 0o644)
	mk("add", ".")
	mk("commit", "-qm", "one")
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p := projectWithRepo("demo", repo)
	p.TestCommands = cmds
	if err := svc.Store.WriteJSON("plans/projects/demo.json", p); err != nil {
		t.Fatal(err)
	}
	if err := svc.Store.WriteFile("plans/policy/v1.0.0.md", []byte("# Policy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	return svc, repo
}

func fileClaim(t *testing.T, svc *Service, task, file string) {
	t.Helper()
	ses, err := svc.RegisterSession("a", "demo", task, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", task)
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: domain.ReportFiles, Files: []string{file}, ContextID: ctx}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: domain.ReportTests, Test: &domain.TestEvidence{Command: "go test", ExitCode: 0},
		ContextID: ctx}); err != nil {
		t.Fatal(err)
	}
}

func cover(t *testing.T, svc *Service, task, command string, tasks []string) {
	t.Helper()
	ses, err := svc.RegisterSession("a", "demo", task, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", task)
	prop, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: "scope-proposal", Body: "cover", ContextID: ctx,
		Amendment: []byte(`{"kind":"coverage","command":"` + command + `","tasks":[` + joinQuoted(tasks) + `]}`)})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.ResolveProposal("demo", prop.ID, "accept", "yes", resolveGrant(svc, "demo", prop.ID, "accept", "yes"))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveBaseline("demo", res.Version, approveGrant(svc, "demo", res.Version)); err != nil {
		t.Fatal(err)
	}
}

func joinQuoted(in []string) string {
	out := ""
	for i, s := range in {
		if i > 0 {
			out += ","
		}
		out += `"` + s + `"`
	}
	return out
}

func statusOf(t *testing.T, a *domain.Assessment, task string) *domain.ItemAssessment {
	t.Helper()
	for i := range a.Items {
		if a.Items[i].ItemID == task {
			return &a.Items[i]
		}
	}
	t.Fatalf("task %s missing", task)
	return nil
}

// Agent exit-0 claims plus a FAILING independent run covering the task:
// implemented-unverified with the failure named. Covers prompt5 §3
// cases 2 and 3 (claims vs failing Tracker run).
func TestIndependentFailureBlocksVerification(t *testing.T) {
	svc, repo := verifyFixture(t, []domain.TestCommand{{Name: "nope", Argv: []string{"sh", "-c", "exit 1"}}})
	cover(t, svc, "TRK-DEMO-0002", "nope", []string{"TRK-DEMO-0002"})
	os.WriteFile(filepath.Join(repo, "work.txt"), []byte("wip\n"), 0o644)
	fileClaim(t, svc, "TRK-DEMO-0002", "work.txt")
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	it := statusOf(t, a, "TRK-DEMO-0002")
	if it.Status != domain.StatusImplementedUnverified {
		t.Fatalf("status = %s", it.Status)
	}
	found := false
	for _, g := range it.Gaps {
		if strings.HasPrefix(g, "independent validation failed:") {
			found = true
		}
	}
	if !found {
		t.Fatalf("failure gap missing: %v", it.Gaps)
	}
}

// A passing run covering task A cannot verify task B, even with B's
// files claimed and agent exit-0. Covers prompt5 §3 case 7 (no silent
// project-level proof) and the unmapped-only review rule (case 5).
func TestIndependentCoverageIsTaskScoped(t *testing.T) {
	svc, repo := verifyFixture(t, []domain.TestCommand{{Name: "ok", Argv: []string{"echo", "ok"}}})
	cover(t, svc, "TRK-DEMO-0002", "ok", []string{"TRK-DEMO-0002"})
	os.WriteFile(filepath.Join(repo, "b.txt"), []byte("b\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "stray.txt"), []byte("s\n"), 0o644)
	fileClaim(t, svc, "TRK-DEMO-0003", "b.txt")
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if it := statusOf(t, a, "TRK-DEMO-0003"); it.Status != domain.StatusImplementedUnverified {
		t.Fatalf("uncovered task status = %s", it.Status)
	}
	if len(a.Unmapped) != 1 {
		t.Fatalf("stray file must stay a review item: %v", a.Unmapped)
	}
}

// Explicit "*" coverage is the only project-wide proof, and it must
// arrive through owner approval — never by default or agent edit.
func TestStarCoverageNeedsOwnerApproval(t *testing.T) {
	svc, repo := verifyFixture(t, []domain.TestCommand{{Name: "ok", Argv: []string{"echo", "ok"}}})
	base, err := svc.GetBaseline("demo", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(base.ValidationCoverage) != 0 {
		t.Fatalf("import must seed empty coverage: %+v", base.ValidationCoverage)
	}
	cover(t, svc, "TRK-DEMO-0002", "ok", []string{"*"})
	os.WriteFile(filepath.Join(repo, "work.txt"), []byte("wip\n"), 0o644)
	fileClaim(t, svc, "TRK-DEMO-0002", "work.txt")
	fileClaim(t, svc, "TRK-DEMO-0003", "work.txt")
	a, err := svc.Assess("demo")
	if err != nil {
		t.Fatal(err)
	}
	if it := statusOf(t, a, "TRK-DEMO-0002"); it.Status != domain.StatusVerified {
		t.Fatalf("star-covered status = %s (%v)", it.Status, it.Gaps)
	}
	if it := statusOf(t, a, "TRK-DEMO-0003"); it.Status != domain.StatusVerified {
		t.Fatalf("star-covered status = %s (%v)", it.Status, it.Gaps)
	}
}

// Unknown task IDs in a coverage amendment are rejected at apply time.
func TestCoverageAmendmentValidatesTasks(t *testing.T) {
	svc, _ := verifyFixture(t, []domain.TestCommand{{Name: "ok", Argv: []string{"echo", "ok"}}})
	ses, err := svc.RegisterSession("a", "demo", "TRK-DEMO-0002", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", "TRK-DEMO-0002")
	prop, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: "scope-proposal", Body: "bad", ContextID: ctx,
		Amendment: []byte(`{"kind":"coverage","command":"ok","tasks":["TRK-DEMO-NOPE"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", prop.ID, "accept", "yes", resolveGrant(svc, "demo", prop.ID, "accept", "yes")); err == nil {
		t.Fatal("unknown coverage task must fail")
	}
}
