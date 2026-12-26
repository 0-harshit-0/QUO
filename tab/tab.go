package tab

import (
	"fmt"
	"net/http"
	"slices"

	"browser/quo/logger"
)

const maxPort = 65535

type Command struct {
	Action    string
	PageName  string
	PagePath  string
	Completed chan bool
}

type Tab struct {
	ID      int
	Port    uint16
	Serving bool
	server  *http.Server
	Command chan Command
}

type Store struct {
	all          []*Tab
	currentTabId int
	newTabID     int
	portToUse    uint16
}

// New creates a Store configured with the webpages root and cache directories.
func New() *Store {
	return &Store{
		all:          make([]*Tab, 0, 30), // maximum 30 tabs can be opened.
		currentTabId: 0,
		newTabID:     1,
		portToUse:    49153,
	}
}

func (t *Tab) run() {
	for cmd := range t.Command {
		switch cmd.Action {
		case "start_server":
			logger.Log.Info("Open New Webpage", "name", cmd.PageName)

			t.CloseHost()

			if t.Serving {
				logger.Log.Error("Already serving", "port", t.Port)
				fmt.Printf("Already serving at port: %d\n", t.Port)
				cmd.Completed <- true
				continue
			}

			srv, err := startHost(cmd.PagePath, cmd.PageName, t.Port)
			if err != nil {
				fmt.Println(err)
				cmd.Completed <- true
				continue
			}

			t.server = srv
			t.Serving = true
			cmd.Completed <- true
		}
	}
}

func (s *Store) NewTab() {
	logger.Log.Info("Opening New tab", "tab", s.newTabID)

	if s.portToUse > maxPort {
		logger.Log.Error("Ran out of ports")
		panic("No more tabs can be opened")
	}

	t := &Tab{
		ID:      s.newTabID,
		Port:    s.portToUse,
		Serving: false,
		server:  nil,
		Command: make(chan Command),
	}
	go t.run()

	s.all = append(s.all, t)
	s.SwitchTab(t.ID)
	s.newTabID++
	s.portToUse++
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
		logger.Log.Error("Tab does not exist")
		fmt.Println("Tab does not exist")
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
	t.CloseHost()
	close(t.Command)
	s.all = slices.Delete(s.all, idx, idx+1)

	if len(s.all) == 0 {
		s.currentTabId = 0
		logger.Log.Info("All tabs closed")
		return nil
	}

	// Only reassign if the closed tab was the active one.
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
		t.CloseHost()
		close(t.Command)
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
	var tab *Tab
	for _, p := range s.all {
		if p.ID == id {
			tab = p
			break
		}
	}
	return tab
}

func (s *Store) GetCurrentTab() *Tab {
	var tab *Tab
	for _, p := range s.all {
		if p.ID == s.currentTabId {
			tab = p
			break
		}
	}
	return tab
}
