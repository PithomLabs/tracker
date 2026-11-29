package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndVerifyRelease(t *testing.T) {
	root := t.TempDir()
	if _, err := InitRoot(root); err != nil {
		t.Fatal(err)
	}
	svc, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "miniapp.json"), []byte(`{"id":"x"}`), 0o644)
	os.MkdirAll(filepath.Join(root, "internal", "web", "dist"), 0o755)
	os.WriteFile(filepath.Join(root, "internal", "web", "dist", "index.html"), []byte("<html>"), 0o644)
	bin := filepath.Join(root, "tracker-bin")
	os.WriteFile(bin, []byte("binary-bytes"), 0o755)
	b, err := svc.WriteRelease(bin)
	if err != nil {
		t.Fatal(err)
	}
	if b.WebDist == "" || b.Envelope.Manifest == "" || b.Envelope.Artifact == "" {
		t.Fatalf("binding = %+v", b)
	}
	results, err := svc.VerifyRelease(bin)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if !r.OK {
			t.Fatalf("verify failed: %+v", r)
		}
	}
	os.WriteFile(filepath.Join(root, "internal", "web", "dist", "index.html"), []byte("<tampered>"), 0o644)
	results, err = svc.VerifyRelease(bin)
	if err != nil {
		t.Fatal(err)
	}
	ok := true
	for _, r := range results {
		if r.Artifact == "web-dist" && r.OK {
			ok = false
		}
	}
	if !ok {
		t.Fatal("tampered dist must mismatch")
	}
}
