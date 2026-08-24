package service

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"greenhouse/internal/valve"
)

func (s *Service) Recover() (int, error) {
	recovered, err := s.Irrig.Recover()
	if err != nil {
		return 0, err
	}
	return recovered, nil
}

func (s *Service) SaveState(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	payload := map[string]any{
		"valves": s.Valves.Capture(),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "state.json")
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func (s *Service) RestoreState(dir string) error {
	path := filepath.Join(dir, "state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var payload struct {
		Valves map[string]valve.ValveState `json:"valves"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	if payload.Valves != nil {
		s.Valves.Load(payload.Valves)
	}
	return nil
}
