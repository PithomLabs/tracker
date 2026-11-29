package sprite

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBuildArtifact(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "miniapp.json"), []byte(`{"id":"x"}`), 0o644)
	out := filepath.Join(t.TempDir(), "bundle")
	a, err := BuildArtifact(root, out, TestBundle())
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Files) != 2 || a.Bundle == "" {
		t.Fatalf("artifact = %+v", a)
	}
	if _, err := os.Stat(filepath.Join(out, "manifest.json")); err != nil {
		t.Fatal("digest manifest missing")
	}
}

func TestLocalBackendCycle(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "miniapp.json"), []byte(`{"id":"x"}`), 0o644)
	a, err := BuildArtifact(root, filepath.Join(t.TempDir(), "bundle"), TestBundle())
	if err != nil {
		t.Fatal(err)
	}
	var sawDir string
	b := LocalBackend{Run: func(bundleDir string) ([]byte, error) {
		sawDir = bundleDir
		raw, err := os.ReadFile(filepath.Join(bundleDir, "bundle.json"))
		if err != nil {
			return nil, err
		}
		var v map[string]any
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		return []byte(`[{"item_id":"SPR-1","status":"verified"}]`), nil
	}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	tr := Run(ctx, b, "probe", a, TestBundle())
	if !tr.Success || len(tr.Steps) != 4 {
		t.Fatalf("transcript = %+v", tr)
	}
	if sawDir == "" {
		t.Fatal("runner never invoked")
	}
	if _, err := os.Stat(sawDir); !os.IsNotExist(err) {
		t.Fatal("retire must remove the workdir")
	}
}

func TestTransferVerifiesDigests(t *testing.T) {
	b := LocalBackend{}
	ref, err := b.Provision(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Retire(context.Background(), ref)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "f"), []byte("real"), 0o644)
	a := &Artifact{Dir: dir, Files: []FileDigest{{Path: "f", SHA256: "sha256:deadbeef"}}}
	if err := b.Transfer(context.Background(), ref, a); err == nil {
		t.Fatal("digest mismatch must fail transfer")
	}
}

func TestFlyBackendGates(t *testing.T) {
	if _, err := NewFlyBackend("", "ds-1"); err == nil {
		t.Fatal("empty token must fail")
	}
	if _, err := NewFlyBackend("tok", ""); err == nil {
		t.Fatal("empty D-S auth must fail")
	}
	b, err := NewFlyBackend("tok", "ds-1")
	if err != nil {
		t.Fatal(err)
	}
	if b.DSAuth() != "ds-1" {
		t.Fatal("ds auth not recorded")
	}
}
