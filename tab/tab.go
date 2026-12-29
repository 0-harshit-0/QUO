package tab

import (
	"context"
	"fmt"
	"os"
	"slices"

	"browser/quo/logger"
)

type Command struct {
	Action    string
	PageName  string
	PagePath  string
	Completed chan error
}

type Tab struct {
	ID      int
	Page    string
	Command chan Command
	cancel  context.CancelFunc
	tmpFile string
	done    chan struct{}
}

type Store struct {
	all          []*Tab
	currentTabId int
	newTabID     int
	cacheDirPath string
}

// New creates a Store for managing open terminal tabs.
func New(cacheDir string) *Store {
	return &Store{
		all:          make([]*Tab, 0, 30), // maximum 30 tabs can be opened.
		currentTabId: 0,
		newTabID:     1,
		cacheDirPath: cacheDir,
	}
}

func (t *Tab) closeViewer() {
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	if t.tmpFile != "" {
		_ = os.Remove(t.tmpFile)
		t.tmpFile = ""
	}
	t.Page = ""
}

func (t *Tab) OpenPage(name, path string) error {
	completed := make(chan error, 1)
	t.Command <- Command{
		Action:    "open_page",
		PageName:  name,
		PagePath:  path,
		Completed: completed,
	}
	return <-completed
}

func (t *Tab) ClosePage() error {
	completed := make(chan error, 1)
	t.Command <- Command{
		Action:    "close_page",
		Completed: completed,
	}
	return <-completed
}

func (t *Tab) run(cacheDirPath string) {
	defer func() {
		t.closeViewer()
		close(t.done)
	}()

	for cmd := range t.Command {
		switch cmd.Action {
		case "open_page":
			logger.Log.Info("Open New Webpage", "name", cmd.PageName)

			b, err := renderFile(cmd.PagePath)
			if err != nil {
				logger.Log.Error("Failed to render page", "path", cmd.PagePath, "error", err)
				cmd.Completed <- err
				continue
			}

			f, err := os.CreateTemp(cacheDirPath, "quo-page-*")
			if err != nil {
				logger.Log.Error("Failed to create temp file", "error", err)
				cmd.Completed <- err
				continue
			}
			tmpPath := f.Name()
			if _, err := f.Write(b); err != nil {
				f.Close()
				_ = os.Remove(tmpPath)
				logger.Log.Error("Failed to write temp file", "error", err)
				cmd.Completed <- err
				continue
			}
			if err := f.Close(); err != nil {
				_ = os.Remove(tmpPath)
				logger.Log.Error("Failed to close temp file", "error", err)
				cmd.Completed <- err
				continue
			}

			t.closeViewer()

			ctx, cancel := context.WithCancel(context.Background())
			proc, err := openTerminal(ctx, tmpPath)
			if err != nil {
				cancel()
				_ = os.Remove(tmpPath)
				logger.Log.Error("Failed to open terminal", "error", err)
				cmd.Completed <- err
				continue
			}

			t.cancel = cancel
			t.tmpFile = tmpPath
			t.Page = cmd.PageName
			go func() {
				err := proc.Wait()
				if ctx.Err() != nil {
					return // closed or replaced by UI
				}
				if err != nil {
					logger.Log.Error("Viewer exited with error", "tab", t.ID, "error", err)
				} else {
					logger.Log.Info("Viewer closed directly", "tab", t.ID)
				}
				if t.tmpFile == tmpPath {
					t.closeViewer()
				}

			}() // reaps zombie when window closes

			cmd.Completed <- nil

		case "close_page":
			logger.Log.Info("Closing webpage", "tab", t.ID, "name", t.Page)
			t.closeViewer()
			cmd.Completed <- nil
		}
	}
}

func (s *Store) NewTab() {
	logger.Log.Info("Opening New tab", "tab", s.newTabID)

	t := &Tab{
		ID:      s.newTabID,
		Command: make(chan Command),
		done:    make(chan struct{}),
	}
	go t.run(s.cacheDirPath)

	s.all = append(s.all, t)
	s.SwitchTab(t.ID)
	s.newTabID++
}

func (s *Store) SwitchTab(id int) {
	logger.Log.Info("Switching to", "tab", id)

	for _, t := range s.all {
		if t.ID == id {
			s.currentTabId = id
			break
		}
	}

	if s.currentTabId != id {
		logger.Log.Error("Tab does not exist", "tab", id)
	}
}

func (s *Store) CloseTab(id int) error {
	logger.Log.Info("Closing", "tab", id)

	idx := -1
	for i, t := range s.all {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		logger.Log.Info("No tab to close", "tab", id)
		return fmt.Errorf("tab %d does not exist", id)
	}

	t := s.all[idx]
	s.all = slices.Delete(s.all, idx, idx+1)
	close(t.Command)
	<-t.done

	if len(s.all) == 0 {
		s.currentTabId = 0
		logger.Log.Info("All tabs closed")
		return nil
	}

	if s.currentTabId == id {
		s.currentTabId = s.all[0].ID
		logger.Log.Info("Switched to", "tab", s.currentTabId)
	}
	return nil
}

func (s *Store) CloseAllTabs() {
	if len(s.all) == 0 {
		s.currentTabId = 0
		logger.Log.Info("No tabs to close")
		return
	}

	logger.Log.Info("Closing all tabs", "count", len(s.all))

	for _, t := range s.all {
		logger.Log.Info("Closing", "tab", t.ID)
		close(t.Command)
		<-t.done
	}

	clear(s.all)
	s.all = s.all[:0]
	s.currentTabId = 0
	logger.Log.Info("All tabs closed")
}

func (s *Store) GetAllTabs() []*Tab {
	return s.all
}

func (s *Store) GetCurrentTabId() int {
	return s.currentTabId
}

func (s *Store) GetTabById(id int) *Tab {
	for _, p := range s.all {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (s *Store) GetCurrentTab() *Tab {
	return s.GetTabById(s.currentTabId)
}
