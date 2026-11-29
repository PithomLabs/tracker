package store

import (
	"encoding/json"
	"testing"
)

func TestWriteReadJSON(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	type doc struct {
		Name string `json:"name"`
		N    int    `json:"n"`
	}
	if err := s.WriteJSON("a/b.json", doc{Name: "x", N: 3}); err != nil {
		t.Fatal(err)
	}
	var got doc
	if err := s.ReadJSON("a/b.json", &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "x" || got.N != 3 {
		t.Fatalf("round trip failed: %+v", got)
	}
	if !s.Exists("a/b.json") || s.Exists("a/missing.json") {
		t.Fatal("Exists mismatch")
	}
}

func TestEscapeRefused(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"../evil.json", "a/../../evil", "a/../.."} {
		if err := s.WriteJSON(rel, 1); err == nil {
			t.Fatalf("expected refusal for %q", rel)
		}
	}
	// Leading slash is contained, not absolute.
	if err := s.WriteJSON("/abs.json", 1); err != nil {
		t.Fatalf("contained absolute-form path must work: %v", err)
	}
	if !s.Exists("abs.json") {
		t.Fatal("expected abs.json inside root")
	}
}

func TestJSONL(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := s.AppendJSONL("r.jsonl", map[string]int{"i": i}); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := s.ReadJSONL("r.jsonl", func(raw json.RawMessage) error {
		n++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("got %d lines, want 3", n)
	}
	if err := s.ReadJSONL("missing.jsonl", func(json.RawMessage) error {
		t.Fatal("should not be called")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestList(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFile("d/a.json", []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFile("d/b.md", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := s.List("d", ".json")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "a.json" {
		t.Fatalf("list = %v", got)
	}
}
