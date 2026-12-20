package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

type Local struct {
	root string
}

func NewLocal(root string) (*Local, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Local{root: root}, nil
}

func (s *Local) path(key string) string {
	clean := strings.TrimPrefix(filepath.Clean("/"+key), "/")
	return filepath.Join(s.root, clean)
}

func (s *Local) Put(_ context.Context, key, _ string, data []byte) error {
	path := s.path(key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (s *Local) Open(_ context.Context, key string) (*Object, error) {
	file, err := os.Open(s.path(key))
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	return &Object{Body: file, Size: info.Size(), ModTime: info.ModTime()}, nil
}

func (s *Local) Delete(_ context.Context, key string) error {
	err := os.Remove(s.path(key))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *Local) Info() Info {
	return Info{Backend: "local", Path: s.root}
}

func (s *Local) Ping(_ context.Context) error {
	_, err := os.Stat(s.root)
	return err
}

func (s *Local) Exists(_ context.Context, key string) (bool, error) {
	_, err := os.Stat(s.path(key))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
