package nodes

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"browser/quo/logger"
)

const maxCheckedCount = 6

// Node represents a known peer address.
type Node struct {
	Addr         string `json:"addr"`
	Port         int    `json:"port"`
	CheckedCount int    `json:"checked_count"`
}

// Store owns the persisted node list and guards concurrent access.
type Store struct {
	mu   sync.RWMutex
	path string
	all  []Node
}

// New creates a Store backed by nodes.json inside configDir.
func New(configDir string) *Store {
	return &Store{
		path: filepath.Join(configDir, "nodes.json"),
		all:  make([]Node, 0),
	}
}

// Load reads nodes.json and keeps entries with CheckedCount < 6.
func (s *Store) Load() error {
	logger.Log.Info("Loading Nodes Config File")

	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.mu.Lock()
			s.all = s.all[:0]
			s.mu.Unlock()
			return nil
		}
		logger.Log.Error("Error loading nodes", "error", err)
		return err
	}

	var parsed []Node
	if err := json.Unmarshal(data, &parsed); err != nil {
		logger.Log.Error("Error loading nodes", "error", err)
		return err
	}

	filtered := make([]Node, 0, len(parsed))
	for _, n := range parsed {
		if n.CheckedCount < maxCheckedCount {
			filtered = append(filtered, n)
		}
	}

	s.mu.Lock()
	s.all = filtered
	s.mu.Unlock()
	return nil
}

// Add appends a new node if the same addr:port isn't already stored.
func (s *Store) Add(ip string, port int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, n := range s.all {
		if n.Addr == ip && n.Port == port {
			return
		}
	}

	s.all = append(s.all, Node{
		Addr:         ip,
		Port:         port,
		CheckedCount: 0,
	})
}

// Save writes a snapshot of the node list to nodes.json.
func (s *Store) Save() error {
	s.mu.RLock()
	snapshot := make([]Node, len(s.all))
	copy(snapshot, s.all)
	s.mu.RUnlock()

	out, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		logger.Log.Error("Error saving nodes", "error", err)
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		logger.Log.Error("Error creating nodes directory", "error", err)
		return err
	}

	logger.Log.Info("Saving nodes")
	if err := os.WriteFile(s.path, out, 0644); err != nil {
		logger.Log.Error("Error saving nodes", "error", err)
		return err
	}
	return nil
}

// List returns a snapshot copy of all loaded nodes.
func (s *Store) List() []Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Node, len(s.all))
	copy(out, s.all)
	return out
}

// Count returns the number of loaded nodes.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.all)
}

// Sync checks peer liveness and updates the node list.
func (s *Store) Sync() {
	// TODO: implement node liveness checks
}
