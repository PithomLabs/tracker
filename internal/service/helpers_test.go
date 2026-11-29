package service

import (
	"os"
	"os/exec"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ownerauth"
)

func projectWithRepo(name, repo string) domain.Project {
	return domain.Project{
		Name:           name,
		Repos:          []domain.RepoRef{{Name: "r", Path: repo}},
		RoadmapSources: []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}},
		PolicyVersion:  "v1.0.0",
	}
}

func mustContext(t *testing.T, svc *Service, project, task string) string {
	t.Helper()
	ctx, err := svc.GetContext(project, task)
	if err != nil {
		t.Fatal(err)
	}
	return ctx.Snapshot.ID
}

func TestProjectWithRepoHelper(t *testing.T) {
	p := projectWithRepo("x", "/tmp/r")
	if p.PolicyVersion != "v1.0.0" || len(p.Repos) != 1 {
		t.Fatalf("helper = %+v", p)
	}
}

// Owner-grant helpers mint exact-op test grants (throwaway roots only).
// They mirror the service's fingerprint construction; any drift fails
// closed at Verify, which is itself the property under test.
func approveGrant(svc *Service, project, version string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "approve-baseline", project, version, ""))
}

func rejectGrant(svc *Service, project, version, reason string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "reject-baseline", project, version, reason))
}

func acceptGrant(svc *Service, project, task, note string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "accept-item", project, task, note))
}

func resolveGrant(svc *Service, project, proposal, decision, reason string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "resolve-proposal", project, proposal, decision+"\x00"+reason))
}

func adoptGrant(svc *Service, name string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "adopt-draft", name, "", ""))
}

func migrateGrant(svc *Service) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "migrate-ledger", "", "", ""))
}

func mkGit(t *testing.T, repo string) {
	t.Helper()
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
}

func gitCommit(t *testing.T, repo string) {
	t.Helper()
	mk := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	mk("add", ".")
	mk("commit", "-qm", "one")
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wireDep wires task -> dep through an owner-accepted depends amendment.
func wireDep(t *testing.T, svc *Service, task, dep string) {
	t.Helper()
	ses, err := svc.RegisterSession("a", "demo", task, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", task)
	rep, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID, Kind: domain.ReportScope,
		Body: "wire", ContextID: ctx,
		Amendment: []byte(`{"kind":"depends","task":"` + task + `","depends":["` + dep + `"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveProposal("demo", rep.ID, "accept", "yes", resolveGrant(svc, "demo", rep.ID, "accept", "yes")); err != nil {
		t.Fatal(err)
	}
}

// claimFiles files a files claim plus an agent exit-0 test claim.
func claimFiles(t *testing.T, svc *Service, task, file string) {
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
		Kind: domain.ReportTests, Test: &domain.TestEvidence{Command: "t", ExitCode: 0}, ContextID: ctx}); err != nil {
		t.Fatal(err)
	}
}

// coverAmend proposes, accepts, and approves a coverage amendment.
func coverAmend(t *testing.T, svc *Service, task, command string, tasks []string) {
	t.Helper()
	ses, err := svc.RegisterSession("a", "demo", task, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := mustContext(t, svc, "demo", task)
	q := ""
	for i, s := range tasks {
		if i > 0 {
			q += ","
		}
		q += `"` + s + `"`
	}
	prop, err := svc.PutReport(ReportInput{Project: "demo", Session: ses.ID,
		Kind: "scope-proposal", Body: "cover", ContextID: ctx,
		Amendment: []byte(`{"kind":"coverage","command":"` + command + `","tasks":[` + q + `]}`)})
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
