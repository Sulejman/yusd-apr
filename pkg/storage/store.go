package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"yusd-apr/pkg/calculator"
)

type Store struct {
	filepath string
}

func NewStore(filepath string) *Store {
	return &Store{filepath: filepath}
}

func (s *Store) Load() ([]calculator.Snapshot, error) {
	data, err := os.ReadFile(s.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return []calculator.Snapshot{}, nil
		}
		return nil, err
	}

	var snapshots []calculator.Snapshot
	if err := json.Unmarshal(data, &snapshots); err != nil {
		return nil, err
	}

	return snapshots, nil
}

func (s *Store) Save(snapshots []calculator.Snapshot) error {
	dir := filepath.Dir(s.filepath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	data, err := json.MarshalIndent(snapshots, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filepath, data, 0644)
}

func (s *Store) Append(snapshot calculator.Snapshot) error {
	snapshots, err := s.Load()
	if err != nil {
		return err
	}

	snapshots = append(snapshots, snapshot)
	return s.Save(snapshots)
}

func (s *Store) GetLatest() (*calculator.Snapshot, error) {
	snapshots, err := s.Load()
	if err != nil {
		return nil, err
	}

	if len(snapshots) == 0 {
		return nil, fmt.Errorf("no snapshots found")
	}

	return &snapshots[len(snapshots)-1], nil
}
