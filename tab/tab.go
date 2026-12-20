package tab

import (
	"fmt"
	"net/http"

	"browser/quo/logger"
)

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

var (
	Tabs                = make(map[int]*Tab)
	CurrentTabID        = 0
	newTabID            = 1
	portToUse    uint16 = 49153
)

const maxPort = 65535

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

func GetCurrentTab() *Tab {
	return Tabs[CurrentTabID]
}

func NewTab() {
	logger.Log.Info("Opening New tab", "tab", newTabID)

	if portToUse > maxPort {
		logger.Log.Error("Ran out of ports")
		panic("No more tabs can be opened")
	}

	t := &Tab{
		ID:      newTabID,
		Port:    portToUse,
		Serving: false,
		server:  nil,
		Command: make(chan Command),
	}
	go t.run()
	Tabs[t.ID] = t

	newTabID++
	portToUse++

	SwitchTab(t.ID)
}

func SwitchTab(id int) {
	logger.Log.Info("Switching to", "tab", id)

	if _, ok := Tabs[id]; ok {
		CurrentTabID = id
	} else {
		logger.Log.Error("Tab does not exist")
		fmt.Println("Tab does not exist")
	}
}

func CloseTab(id int) {
	logger.Log.Info("Closing", "tab", id)

	t, ok := Tabs[id]
	if ok {
		t.CloseHost()
		close(t.Command)
		delete(Tabs, id)

		if len(Tabs) == 0 {
			CurrentTabID = 0
			logger.Log.Info("All tabs closed")
			return
		}

		for key := range Tabs {
			CurrentTabID = key
			logger.Log.Info("Switched to", "tab", CurrentTabID)
			break
		}
	} else {
		logger.Log.Info("No tab to close")
		fmt.Println("No tab to close or something went wrong")
	}
}

func CloseAllTabs() {
	if len(Tabs) == 0 {
		CurrentTabID = 0
		logger.Log.Info("No tabs to close")
		return
	}

	logger.Log.Info("Closing all tabs", "count", len(Tabs))

	for id, t := range Tabs {
		logger.Log.Info("Closing", "tab", id)
		t.CloseHost()
		close(t.Command)
		delete(Tabs, id)
	}

	CurrentTabID = 0
	logger.Log.Info("All tabs closed")
}
