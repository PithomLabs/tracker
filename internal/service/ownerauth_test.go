package service

import (
	"testing"

	"github.com/PithomLabs/tracker/internal/ownerauth"
)

// TestOwnerMethodsRejectZeroGrant proves every privileged service method
// enforces authorization itself, even for otherwise-valid targets on a
// throwaway root. Direct invocation without a grant always fails.
func TestOwnerMethodsRejectZeroGrant(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n- Acceptance: done.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	var zero ownerauth.Grant
	if err := svc.ApproveBaseline("demo", "v1", zero); err == nil {
		t.Fatal("approve without grant must fail")
	}
	if err := svc.RejectBaseline("demo", "v1", "no", zero); err == nil {
		t.Fatal("reject without grant must fail")
	}
	if err := svc.AcceptItem("demo", "TRK-DEMO-0002", "n", zero); err == nil {
		t.Fatal("accept without grant must fail")
	}
	if err := svc.AdoptDraft("demo", zero); err == nil {
		t.Fatal("adopt without grant must fail")
	}
	if _, err := svc.ResolveProposal("demo", "nope", "reject", "no", zero); err == nil {
		t.Fatal("resolve without grant must fail")
	}
	if _, err := svc.MigrateLedger(false, zero); err == nil {
		t.Fatal("migrate-apply without grant must fail")
	}
	if _, err := svc.MigrateLedger(true, zero); err != nil {
		t.Fatalf("migrate dry-run needs no grant: %v", err)
	}
}

// TestOwnerGrantIsOperationScoped proves a grant minted for one action
// cannot be reused for another, even on the same root and project.
func TestOwnerGrantIsOperationScoped(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n\n- Acceptance: done.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	approve := approveGrant(svc, "demo", "v1")
	if err := svc.AcceptItem("demo", "TRK-DEMO-0002", "n", approve); err == nil {
		t.Fatal("approve grant must not authorize accept")
	}
	if err := svc.ApproveBaseline("demo", "v2", approve); err == nil {
		t.Fatal("v1 grant must not authorize v2")
	}
}
