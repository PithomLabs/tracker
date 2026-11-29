// Package store persists Tracker records as files under the repo root.
// All planning and runtime records live under plans/; secrets and scratch
// live under .tracker/. Paths never escape the root.
package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Store is a root-anchored filesystem record store.
type Store struct {
	root string
}

// New opens the store at root, which must exist.
func New(root string) (*Store, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("store: root %s is not a directory", abs)
	}
	return &Store{root: abs}, nil
}

// Root returns the absolute store root.
func (s *Store) Root() string { return s.root }

// Abs resolves rel inside the root, refusing traversal outside it.
// Maintenance paths (backup/reset) delete or archive through this;
// there is intentionally no Store.Remove.
func (s *Store) Abs(rel string) (string, error) { return s.join(rel) }

func (s *Store) join(rel string) (string, error) {
	for _, seg := range strings.Split(rel, "/") {
		if seg == ".." {
			return "", fmt.Errorf("store: path escapes root: %s", rel)
		}
	}
	clean := filepath.Clean("/" + rel)
	return filepath.Join(s.root, clean), nil
}

// WriteJSON writes v as indented JSON at rel, creating parent dirs.
func (s *Store) WriteJSON(rel string, v any) error {
	p, err := s.join(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(raw, '\n'), 0o644)
}

// ReadJSON reads JSON at rel into v.
func (s *Store) ReadJSON(rel string, v any) error {
	p, err := s.join(rel)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// Exists reports whether rel exists.
func (s *Store) Exists(rel string) bool {
	p, err := s.join(rel)
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// AppendJSONL appends v as one JSON line at rel.
func (s *Store) AppendJSONL(rel string, v any) error {
	p, err := s.join(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(raw, '\n'))
	return err
}

// ReadJSONL calls fn for each JSON line at rel. Missing file reads as empty.
func (s *Store) ReadJSONL(rel string, fn func(raw json.RawMessage) error) error {
	p, err := s.join(rel)
	if err != nil {
		return err
	}
	f, err := os.Open(p)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		if err := fn(append(json.RawMessage(nil), line...)); err != nil {
			return err
		}
	}
	return sc.Err()
}

// WriteFile writes raw bytes at rel with perm, creating parent dirs.
func (s *Store) WriteFile(rel string, data []byte, perm os.FileMode) error {
	p, err := s.join(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, perm)
}

// ReadFile reads raw bytes at rel.
func (s *Store) ReadFile(rel string) ([]byte, error) {
	p, err := s.join(rel)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

// List returns names under dir with the given suffix ("" matches all files).
//
// NOTE: there is deliberately no Remove method. Governance history is
// append-only; deletion has no legitimate use on the store path.
func (s *Store) List(dir, suffix string) ([]string, error) {
	p, err := s.join(dir)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() || (suffix != "" && !strings.HasSuffix(e.Name(), suffix)) {
			continue
		}
		out = append(out, e.Name())
	}
	return out, nil
}
