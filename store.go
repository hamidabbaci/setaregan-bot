package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type PushMessage struct {
	Time string
	Text string
}
type store struct {
	mu      sync.RWMutex
	dir     string
	users   map[int64]bool
	records []PushMessage
}

func openStore(dir string) (*store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	s := &store{dir: dir}
	for name, value := range map[string]any{"users.json": &s.users, "history.json": &s.records} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(data, value); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if s.users == nil {
		s.users = make(map[int64]bool)
	}
	return s, nil
}
func (s *store) save(name string, value any) error {
	f, err := os.CreateTemp(s.dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(value)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(s.dir, name))
}
func (s *store) subscribe(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.users[id] {
		return nil
	}
	old, present := s.users[id]
	s.users[id] = true
	if err := s.save("users.json", s.users); err != nil {
		if present {
			s.users[id] = old
		} else {
			delete(s.users, id)
		}
		return err
	}
	return nil
}
func (s *store) record(msg PushMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := append(s.records, msg)
	if err := s.save("history.json", next); err != nil {
		return err
	}
	s.records = next
	return nil
}
func (s *store) history() []PushMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]PushMessage{}, s.records...)
}
func (s *store) recipients() []int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]int64, 0, len(s.users))
	for id, active := range s.users {
		if active {
			ids = append(ids, id)
		}
	}
	return ids
}
