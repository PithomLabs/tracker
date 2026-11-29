package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ledger"
	"github.com/PithomLabs/tracker/internal/ownerauth"
)

func updateGrant(svc *Service, project string, paths ...string) ownerauth.Grant {
	return ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "update-sources", project, "", strings.Join(paths, "\x00")))
}

// updateFixture builds a root with project demo (two roadmap files,
// approved v1) and returns service + root.
func updateFixture(t *testing.T) (*Service, string) {
	t.Helper()
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, "road.md"), "# Plan\n\n## Task One\n\n- Role: task\nBody.\n")
	writeFile(t, filepath.Join(repo, "road2.md"), "# Plan Two\n\n## Task Uno\n\n- Role: task\nBody.\n")
	svc, err := Open(root)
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
	if err := svc.ApproveBaseline("demo", "v1", approveGrant(svc, "demo", "v1")); err != nil {
		t.Fatal(err)
	}
	return svc, root
}

func countEvents(t *testing.T, svc *Service, typ ledger.EventType) int {
	t.Helper()
	l, err := svc.ledgerFor("demo")
	if err != nil {
		t.Fatal(err)
	}
	events, err := l.Read()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i := range events {
		if events[i].EventType == typ {
			n++
		}
	}
	return n
}

func TestUpdateSourcesHappyPath(t *testing.T) {
	svc, root := updateFixture(t)
	rep, err := svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md"))
	if err != nil {
		t.Fatal(err)
	}
	if rep.EventID == "" || rep.AlreadyCurrent {
		t.Fatalf("receipt = %+v", rep)
	}
	if len(rep.Previous) != 1 || len(rep.New) != 1 || rep.New[0].SHA256 == "" {
		t.Fatalf("receipt refs = %+v", rep)
	}
	p, err := svc.GetProject("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.RoadmapSources) != 1 || p.RoadmapSources[0].Path != "r:road2.md" {
		t.Fatalf("manifest = %+v", p.RoadmapSources)
	}
	if n := countEvents(t, svc, ledger.RoadmapSourceUpdated); n != 1 {
		t.Fatalf("update events = %d", n)
	}
	// Manifest backup must exist.
	recs, err := svc.Store.List("plans/records", ".json")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range recs {
		if strings.HasPrefix(r, "manifest-demo-") {
			found = true
		}
	}
	if !found {
		t.Fatalf("manifest backup missing: %v", recs)
	}
	// Harvest now reads the new source.
	draft, err := svc.HarvestDraft("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Items) == 0 || draft.Items[0].Title != "Plan Two" {
		t.Fatalf("harvest = %+v", draft.Items)
	}
	// Baselines untouched by the operation itself.
	_ = root
	names, err := svc.Store.List("plans/baselines/demo", ".json")
	if err != nil || len(names) != 1 {
		t.Fatalf("baselines = %v %v", names, err)
	}
	// Idempotent retry: same desired sources, no new event.
	rep2, err := svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !rep2.AlreadyCurrent || rep2.EventID != rep.EventID {
		t.Fatalf("retry = %+v", rep2)
	}
	if n := countEvents(t, svc, ledger.RoadmapSourceUpdated); n != 1 {
		t.Fatalf("retry duplicated the event: %d", n)
	}
}

func TestUpdateSourcesAuth(t *testing.T) {
	svc, _ := updateFixture(t)
	if _, err := svc.UpdateSources("demo", []string{"r:road2.md"}, ownerauth.Grant{}); err == nil {
		t.Fatal("zero grant must fail")
	}
	other := ownerauth.TestGrant(ownerauth.OpFingerprint(svc.Root(), "approve-baseline", "demo", "v1", ""))
	if _, err := svc.UpdateSources("demo", []string{"r:road2.md"}, other); err == nil {
		t.Fatal("foreign-op grant must fail")
	}
	tampered := updateGrant(svc, "demo", "r:road.md")
	if _, err := svc.UpdateSources("demo", []string{"r:road2.md"}, tampered); err == nil {
		t.Fatal("param-changed grant must fail")
	}
}

func TestUpdateSourcesValidation(t *testing.T) {
	svc, root := updateFixture(t)
	g := func(paths ...string) ownerauth.Grant { return updateGrant(svc, "demo", paths...) }
	if _, err := svc.UpdateSources("nope", []string{"r:road.md"}, updateGrant(svc, "nope", "r:road.md")); err == nil {
		t.Fatal("unknown project must fail")
	}
	if _, err := svc.UpdateSources("demo", []string{"zz:road.md"}, g("zz:road.md")); err == nil {
		t.Fatal("unknown repo must fail")
	}
	for _, bad := range []string{"../x.md", "r:../x.md", "/abs.md"} {
		if _, err := svc.UpdateSources("demo", []string{bad}, g(bad)); err == nil {
			t.Fatalf("traversal %q must fail", bad)
		}
	}
	if _, err := svc.UpdateSources("demo", []string{"r:missing.md"}, g("r:missing.md")); err == nil {
		t.Fatal("missing file must fail")
	}
	// Symlink escape: link dir inside repo pointing outside.
	var repoPath string
	if p, err := svc.GetProject("demo"); err == nil {
		repoPath = p.Repos[0].Path
	} else {
		t.Fatal(err)
	}
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "evil.md"), []byte("# Evil\n"), 0o644)
	if err := os.Symlink(outside, filepath.Join(repoPath, "linkdir")); err != nil {
		t.Skip("symlinks unavailable")
	}
	_ = root
	if _, err := svc.UpdateSources("demo", []string{"r:linkdir/evil.md"}, g("r:linkdir/evil.md")); err == nil {
		t.Fatal("symlink escape must fail")
	}
}

func TestUpdateSourcesIncompleteRecovery(t *testing.T) {
	svc, root := updateFixture(t)
	if _, err := svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md")); err != nil {
		t.Fatal(err)
	}
	// Simulate crash between event append and manifest rename: manifest
	// still shows previous sources while the event records the new ones.
	p, err := svc.GetProject("demo")
	if err != nil {
		t.Fatal(err)
	}
	p.RoadmapSources = []domain.RoadmapSource{{Path: "road.md", Kind: "markdown"}}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := svc.Store.Abs("plans/projects/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	// Consumers refuse against the stale manifest with recovery guidance.
	if _, err := svc.HarvestDraft("demo"); err == nil || !strings.Contains(err.Error(), "retry update-sources") {
		t.Fatalf("harvest must refuse stale manifest: %v", err)
	}
	if _, err := svc.ImportRoadmap("demo"); err == nil || !strings.Contains(err.Error(), "retry update-sources") {
		t.Fatalf("import must refuse stale manifest: %v", err)
	}
	// Retry completes without duplicating the event.
	rep, err := svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md"))
	if err != nil {
		t.Fatal(err)
	}
	if rep.AlreadyCurrent {
		t.Fatal("completion retry is not already-current")
	}
	if n := countEvents(t, svc, ledger.RoadmapSourceUpdated); n != 1 {
		t.Fatalf("events = %d, want exactly 1", n)
	}
	if _, err := svc.HarvestDraft("demo"); err != nil {
		t.Fatalf("harvest after recovery: %v", err)
	}
	_ = root
}

func TestUpdateSourcesTornManifest(t *testing.T) {
	svc, root := updateFixture(t)
	if _, err := svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md")); err != nil {
		t.Fatal(err)
	}
	abs, err := svc.Store.Abs("plans/projects/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte("{torn"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.HarvestDraft("demo"); err == nil {
		t.Fatal("torn manifest must refuse")
	}
	// Restore from the manifest backup the op wrote, then retry.
	recs, err := svc.Store.List("plans/records", ".json")
	if err != nil {
		t.Fatal(err)
	}
	var bak string
	for _, r := range recs {
		if strings.HasPrefix(r, "manifest-demo-") {
			bak = r
		}
	}
	if bak == "" {
		t.Fatal("manifest backup missing")
	}
	raw, err := os.ReadFile(filepath.Join(root, "plans", "records", bak))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md")); err != nil {
		t.Fatalf("retry after restore: %v", err)
	}
}

func TestUpdateSourcesConcurrent(t *testing.T) {
	svc, _ := updateFixture(t)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.UpdateSources("demo", []string{"r:road2.md"}, updateGrant(svc, "demo", "r:road2.md"))
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent same-op: %v", err)
		}
	}
	if n := countEvents(t, svc, ledger.RoadmapSourceUpdated); n != 1 {
		t.Fatalf("concurrent events = %d, want exactly 1", n)
	}
	p, err := svc.GetProject("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.RoadmapSources) != 1 || p.RoadmapSources[0].Path != "r:road2.md" {
		t.Fatalf("manifest = %+v", p.RoadmapSources)
	}
}
