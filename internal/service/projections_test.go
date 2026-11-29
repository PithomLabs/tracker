package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRebuildByteEquality(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	setupProject(t, root, "demo", "# Plan\n\n## Task One\n\n- Role: task\nBody.\n")
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportRoadmap("demo"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Rebuild("demo"); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(root, "plans", "projections", "demo", "taxonomy-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Rebuild("demo"); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(root, "plans", "projections", "demo", "taxonomy-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("rebuild must be byte-identical")
	}
	seq, gov, err := svc.LedgerHead("demo")
	if err != nil || seq == 0 || gov == 0 {
		t.Fatalf("head = %d/%d, %v", seq, gov, err)
	}
}
