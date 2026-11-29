package git

import (
	"os"
	"os/exec"
	"testing"
)

func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main", "-q")
	os.WriteFile(dir+"/f.txt", []byte("hi\n"), 0o644)
	run("add", ".")
	run("commit", "-qm", "one")
	return dir
}

func TestInspectCleanAndDirty(t *testing.T) {
	dir := initRepo(t)
	if !IsRepo(dir) {
		t.Fatal("expected repo")
	}
	if IsRepo(t.TempDir()) {
		t.Fatal("empty dir must not be a repo")
	}
	head, err := HEAD(dir)
	if err != nil || len(head) != 40 {
		t.Fatalf("head = %q, %v", head, err)
	}
	br, err := Branch(dir)
	if err != nil || br != "main" {
		t.Fatalf("branch = %q, %v", br, err)
	}
	st, err := Status(dir)
	if err != nil || st != "" {
		t.Fatalf("clean status = %q, %v", st, err)
	}
	os.WriteFile(dir+"/f.txt", []byte("changed\n"), 0o644)
	st, err = Status(dir)
	if err != nil || st == "" {
		t.Fatal("expected dirty status")
	}
	names, err := ChangedNames(dir, head)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "f.txt" {
		t.Fatalf("changed = %v", names)
	}
	logs, err := Log(dir, 5)
	if err != nil || len(logs) != 1 {
		t.Fatalf("log = %v, %v", logs, err)
	}
}
