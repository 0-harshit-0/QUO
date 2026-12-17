package webpages

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"browser/quo/logger"
)

const maxVisiblePages = 9

// Webpage holds metadata for a local webpage folder.
type Webpage struct {
	ID        int
	Name      string
	Path      string
	UpdatedAt time.Time
}

// Store owns all discovered webpages and the active view shown to the user.
type Store struct {
	rootDir     string
	historyPath string
	all         []*Webpage
	current     []*Webpage
}

// New creates a Store configured with the webpages root and cache directories.
func New(rootDir, cacheDir string) *Store {
	return &Store{
		rootDir:     rootDir,
		historyPath: filepath.Join(cacheDir, "history.json"),
		all:         make([]*Webpage, 0),
		current:     make([]*Webpage, 0, maxVisiblePages),
	}
}

// LoadAll scans rootDir and caches metadata for every webpage directory.
func (s *Store) LoadAll() error {
	entries, err := os.ReadDir(s.rootDir)
	if err != nil {
		return err
	}

	s.all = s.all[:0]
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		path := filepath.Join(s.rootDir, entry.Name())
		info, err := os.Stat(path)
		if err != nil {
			continue
		}

		s.all = append(s.all, &Webpage{
			ID:        len(s.all) + 1,
			Name:      entry.Name(),
			Path:      path,
			UpdatedAt: info.ModTime(),
		})
	}
	return nil
}

func (s *Store) readHistory() ([]string, error) {
	data, err := os.ReadFile(s.historyPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var history []string
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}
	return history, nil
}

// LoadHistory populates the active view from history.json.
func (s *Store) LoadHistory() error {
	history, err := s.readHistory()
	if err != nil {
		return err
	}

	s.current = s.current[:0]
	for _, name := range history {
		path := filepath.Join(s.rootDir, name)
		info, err := os.Stat(path)
		if err != nil {
			// Skip folders that no longer exist on disk
			continue
		}

		s.current = append(s.current, &Webpage{
			ID:        len(s.current) + 1,
			Name:      name,
			Path:      path,
			UpdatedAt: info.ModTime(),
		})
	}
	return nil
}

// Search filters cached webpages by prefix and stores up to maxVisiblePages results.
func (s *Store) Search(query string) {
	s.current = s.current[:0]
	for _, page := range s.all {
		if query != "" && !strings.HasPrefix(page.Name, query) {
			continue
		}

		// Copy so updating the display ID doesn't mutate s.all
		p := *page
		p.ID = len(s.current) + 1
		s.current = append(s.current, &p)

		if len(s.current) >= maxVisiblePages {
			break
		}
	}
}

// Get returns the webpage at the 0-based index in the active view.
func (s *Store) Get(index int) (*Webpage, bool) {
	if index < 0 || index >= len(s.current) {
		return nil, false
	}
	return s.current[index], true
}

// UpdateHistory prepends name to history.json, keeping the latest 9 entries.
func (s *Store) UpdateHistory(name string) error {
	history, err := s.readHistory()
	if err != nil {
		return err
	}

	history = append([]string{name}, history...)
	if len(history) > maxVisiblePages {
		history = history[:maxVisiblePages]
	}

	out, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.historyPath), 0755); err != nil {
		return err
	}

	logger.Log.Info("Update webpages history", "name", name)
	return os.WriteFile(s.historyPath, out, 0644)
}

// List prints the active view to stdout.
func (s *Store) List() {
	for i, site := range s.current {
		fmt.Printf(
			"%d - %s | Last Updated: %s\n",
			i+1,
			site.Name,
			site.UpdatedAt.Format("2006-01-02 15:04:05"),
		)
	}
}
