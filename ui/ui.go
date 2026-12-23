package ui

import (
	"browser/quo/nodes"
	"browser/quo/quicksync"
	"browser/quo/settings"
	"browser/quo/tab"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type screen int

const (
	screenMain screen = iota
	screenSwitchTab
	screenSettings
)

type model struct {
	choices       []string
	subChoices    []int
	cursor        int
	selected      int
	nodeStore     *nodes.Store
	settingsStore *settings.Store
	localIPs      []string
	screen        screen
	status        string // optional feedback like "Tab does not exist"
}

func initialModel(nodeStore *nodes.Store, settingsStore *settings.Store) model {
	return model{
		choices: []string{
			"Quit",
			"New tab",
			"Switch tab",
			"Close current tab",
			"Search Webpages",
			"Close Webpage",
			"Sync Nodes",
			"Refresh Node List",
			"Settings",
		},
		subChoices:    []int{},
		selected:      -1,
		nodeStore:     nodeStore,
		settingsStore: settingsStore,
		localIPs:      quicksync.GetLocalIPs(),
		status:        "",
	}
}

func Create(nodeStore *nodes.Store, settingsStore *settings.Store) {
	p := tea.NewProgram(initialModel(nodeStore, settingsStore))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func (m model) formatState() string {
	return fmt.Sprintf(
		"Current Tab: %d | Total tabs: %d | Current IP: %v | Sync: %t | Nodes: %d",
		tab.CurrentTabID, len(tab.Tabs), m.localIPs, m.settingsStore.Read().Sync, m.nodeStore.Count(),
	)
}

func (m model) updateMain(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "esc", "q", "0":
			tab.CloseAllTabs()
			return m, tea.Quit

		case "up", "w":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "s":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case "enter", "space":
			switch m.choices[m.cursor] {
			case "Quit":
				tab.CloseAllTabs()
				return m, tea.Quit
			case "New tab":
				tab.NewTab()
			case "Switch tab":
				m.subChoices = m.subChoices[:0]

				for _, tab := range tab.Tabs {
					m.subChoices = append(m.subChoices, tab.ID)
				}
				if len(m.subChoices) == 0 {
					m.status = "No Tab Open"
				} else {
					m.screen = screenSwitchTab
					m.status = ""
					m.cursor = 0
				}
			case "Close current tab":
				tab.CloseTab(tab.CurrentTabID)
			case "Settings":
				m.subChoices = m.subChoices[:0]

				m.subChoices = []int{1, 2, 3, 4}
				m.screen = screenSettings
				m.status = ""
				m.cursor = 0
			}
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}
func (m model) updateSwitchTab(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		case "esc":
			m.screen = screenMain
			m.status = ""
			m.cursor = 0
		case "up", "w":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "s":
			if m.cursor < len(m.subChoices)-1 {
				m.cursor++
			}
		case "enter", "space":
			tab.SwitchTab(m.subChoices[m.cursor])
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}
func (m model) updateSettings(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		case "esc":
			m.screen = screenMain
			m.status = ""
			m.cursor = 0
		case "up", "w":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "s":
			if m.cursor < len(m.subChoices)-1 {
				m.cursor++
			}
		case "enter", "space":
			if err := m.settingsStore.Update(m.subChoices[m.cursor]); err != nil {
				m.status = fmt.Sprintf("Failed to update setting: %v", err)
			} else {
				m.status = "Saved (restart browser to apply)"
			}
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func (m model) viewMain() string {
	s := ""

	// Iterate over our choices
	for i, choice := range m.choices {
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor!
		}
		s += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	// The footer
	s += "\nUse arrow keys to navigate. Enter to select and press q to quit.\n"

	return s
}
func (m model) viewSwitchTab() string {
	s := ""

	for i, id := range m.subChoices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		t, ok := tab.Tabs[id]
		if !ok {
			continue
		}

		if t.Serving {
			s += fmt.Sprintf("%s %d - Running a host on %d\n", cursor, t.ID, t.Port)
		} else {
			s += fmt.Sprintf("%s %d - Available\n", cursor, t.ID)
		}
	}

	s += "\nUse arrow keys to navigate. ENTER to select and press ESC to go back.\n"
	return s
}
func (m model) viewSettings() string {
	cfg := m.settingsStore.Read()
	s := ""

	for i, id := range m.subChoices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		var name string
		var val bool
		switch id {
		case 1:
			name, val = "Sync", cfg.Sync
		case 2:
			name, val = "Send Nodes", cfg.SendNodes
		case 3:
			name, val = "Receive Nodes", cfg.ReceiveNodes
		case 4:
			name, val = "Use Temp IPv6", cfg.UseTempIP6
		}

		s += fmt.Sprintf("%s %d - %s: %t\n", cursor, id, name, val)
	}

	s += "\nUse arrow keys to navigate. ENTER to toggle and press ESC to go back. Make sure to restart the browser after updating the settings.\n"
	return s
}

func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			tab.CloseAllTabs()
			return m, tea.Quit
		}

		switch m.screen {
		case screenMain:
			return m.updateMain(msg)
		case screenSwitchTab:
			return m.updateSwitchTab(msg)
		case screenSettings:
			return m.updateSettings(msg)
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	var body string

	switch m.screen {
	case screenMain:
		body = m.viewMain()
	case screenSwitchTab:
		body = m.viewSwitchTab()
	case screenSettings:
		body = m.viewSettings()
	}

	s := m.formatState() + "\n\n" + body
	if m.status != "" {
		s += "\nStatus: " + m.status + "\n"
	}

	v := tea.NewView(s)
	// v.AltScreen = true
	return v
}
