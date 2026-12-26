package webpages

import (
	"browser/quo/logger"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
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
	all         []Webpage
	history     []Webpage
}

// New creates a Store configured with the webpages root and cache directories.
func New(rootDir, cacheDir string) *Store {
	return &Store{
		rootDir:     rootDir,
		historyPath: filepath.Join(cacheDir, "history.json"),
		all:         make([]Webpage, 0, maxVisiblePages),
		history:     make([]Webpage, 0, maxVisiblePages),
	}
}

func (s *Store) readWebpages(searchCallback func(name string) bool) error {
	f, err := os.Open(s.rootDir)
	if err != nil {
		return err
	}
	defer f.Close()

	s.all = s.all[:0]
	for {
		entries, err := f.ReadDir(3)
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			if searchCallback != nil && !searchCallback(entry.Name()) {
				continue
			}

			info, err := entry.Info()
			if err != nil {
				// Handle error (e.g., directory was deleted between ReadDir and Info)
				continue
			}

			path := filepath.Join(s.rootDir, entry.Name())
			s.all = append(s.all, Webpage{
				ID:        len(s.all) + 1,
				Name:      entry.Name(),
				Path:      path,
				UpdatedAt: info.ModTime(),
			})
		}

		// io.EOF indicates we have reached the end of the directory
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// LoadAll scans rootDir for every webpage directory.
func (s *Store) Load() error {
	return s.readWebpages(nil)
}

func (s *Store) LoadHistory() error {
	data, err := os.ReadFile(s.historyPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	if err := json.Unmarshal(data, &s.history); err != nil {
		return err
	}

	return nil
}

// Search filters cached webpages by prefix and stores up to maxVisiblePages results.
func (s *Store) Search(query string) error {
	// If query is empty, skip the callback entirely so all pages load
	if query == "" {
		return s.readWebpages(nil)
	}

	return s.readWebpages(func(pageName string) bool {
		return strings.HasPrefix(pageName, query)
	})
}

func (s *Store) Read() []Webpage {
	return s.all
}

func (s *Store) ReadHistory() []Webpage {
	return s.history
}

// UpdateHistory prepends the matching webpage to history.json, keeping the latest 9 entries.
func (s *Store) UpdateHistory(name string) error {
	var entry Webpage
	found := false
	for _, p := range s.all {
		if p.Name == name {
			entry = p
			found = true
			break
		}
	}
	if !found {
		return errors.New("webpage not found: " + name)
	}

	// Build a fresh slice so s.history isn't modified if writing to disk fails.
	next := make([]Webpage, 0, maxVisiblePages)
	next = append(next, entry)
	for _, p := range s.history {
		if p.Name == name {
			continue // avoid duplicate entries
		}
		if len(next) >= maxVisiblePages {
			break
		}
		next = append(next, p)
	}

	// Re-number IDs to match display order (1..9).
	for i := range next {
		next[i].ID = i + 1
	}

	out, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.historyPath), 0755); err != nil {
		return err
	}

	if err := os.WriteFile(s.historyPath, out, 0644); err != nil {
		return err
	}

	s.history = next
	logger.Log.Info("Update webpages history", "name", name)
	return nil
}
