package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

func load(path string) (Store, error) {
	s := Store{NextID: 1}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return s, nil
	}
	if err = json.Unmarshal(b, &s); err != nil {
		return Store{NextID: 1}, fmt.Errorf("corrupt task file %s: %w", path, err)
	}
	if s.NextID < 1 {
		s.NextID = 1
	}
	for _, t := range s.Tasks {
		if t.ID >= s.NextID {
			s.NextID = t.ID + 1
		}
	}
	return s, nil
}

func save(path string, s Store) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
