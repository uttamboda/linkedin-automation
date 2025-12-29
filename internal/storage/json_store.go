package storage

import (
	"encoding/json"
	"os"
	"sync"

	"linkedin-automation/internal/logger"
)

type JSONStore struct {
	File  string
	mu    sync.Mutex
	State *State
}

func NewJSONStore(file string) *JSONStore {
	store := &JSONStore{
		File: file,
		State: &State{
			SentConnections: make(map[string]bool),
			SentMessages:    make(map[string]bool),
		},
	}
	store.Load()
	return store
}

func (s *JSONStore) Load() {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.File)
	if err != nil {
		logger.Info("No previous state found, starting fresh")
		return
	}

	_ = json.Unmarshal(data, s.State)
	logger.Info("State restored from disk")
}

func (s *JSONStore) Save() {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, _ := json.MarshalIndent(s.State, "", "  ")
	_ = os.WriteFile(s.File, data, 0644)
	logger.Info("State saved to disk")
}
