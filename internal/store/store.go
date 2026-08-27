package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Store struct {
	root string
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{root: dir}, nil
}

func (s *Store) Root() string {
	return s.root
}

func (s *Store) Path(key string) string {
	return filepath.Join(s.root, filepath.FromSlash(Normalize(key)))
}

func (s *Store) Exists(key string) bool {
	info, err := os.Stat(s.Path(key))
	return err == nil && info.Mode().IsRegular()
}

func (s *Store) Write(key string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	target := s.Path(key)
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func (s *Store) Read(key string, value any) error {
	data, err := os.ReadFile(s.Path(key))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func (s *Store) Remove(key string) error {
	err := os.Remove(s.Path(key))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *Store) List(prefix string) ([]string, error) {
	base := filepath.Join(s.root, filepath.FromSlash(Normalize(prefix)))
	var keys []string
	err := filepath.Walk(base, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(s.root, path)
		if relErr != nil {
			return relErr
		}
		keys = append(keys, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(keys)
	return keys, err
}

func (s *Store) HasAny(prefix string) bool {
	keys, err := s.List(prefix)
	return err == nil && len(keys) > 0
}

func (s *Store) Clean(prefix string) error {
	base := s.Path(prefix)
	entries, err := os.ReadDir(base)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		target := filepath.Join(base, entry.Name())
		if err := os.RemoveAll(target); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) String() string {
	return fmt.Sprintf("store(%s)", s.root)
}

func Normalize(key string) string {
	return strings.Trim(strings.TrimSpace(key), "/")
}
