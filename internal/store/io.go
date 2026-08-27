package store

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

type FileInfo struct {
	Key    string `json:"key"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Snapshot struct {
	Root  string     `json:"root"`
	Files []FileInfo `json:"files"`
}

func (s *Store) Snapshot(prefix string) (*Snapshot, error) {
	keys, err := s.List(prefix)
	if err != nil {
		return nil, err
	}
	snapshot := &Snapshot{Root: s.root}
	for _, key := range keys {
		info, statErr := os.Stat(s.Path(key))
		if statErr != nil {
			return nil, statErr
		}
		digest, hashErr := fileSHA256(s.Path(key))
		if hashErr != nil {
			return nil, hashErr
		}
		snapshot.Files = append(snapshot.Files, FileInfo{
			Key:    key,
			Size:   info.Size(),
			SHA256: digest,
		})
	}
	return snapshot, nil
}

func (s *Store) CopyTo(dst *Store, prefix string) (int, error) {
	keys, err := s.List(prefix)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, key := range keys {
		data, readErr := os.ReadFile(s.Path(key))
		if readErr != nil {
			return count, readErr
		}
		target := dst.Path(key)
		if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
			return count, mkErr
		}
		if writeErr := os.WriteFile(target, data, 0o644); writeErr != nil {
			return count, writeErr
		}
		count++
	}
	return count, nil
}

func (s *Store) Count(prefix string) (int, error) {
	keys, err := s.List(prefix)
	return len(keys), err
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
