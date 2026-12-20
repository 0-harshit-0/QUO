package ui

import (
	"browser/quo/nodes"
	"browser/quo/quicksync"
	"browser/quo/tab"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type screen int

const (
	screenMain screen = iota
	screenSwitchTab
)

type model struct {
	choices     []string
	subChoices  []int
	cursor      int
	selected    int
	nodeStore   *nodes.Store
	syncEnabled bool
	localIPs    []string
	screen      screen
	status      string // optional feedback like "Tab does not exist"
}

func initialModel(nodeStore *nodes.Store, syncEnabled bool) model {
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
		subChoices:  []int{},
		selected:    -1,
		nodeStore:   nodeStore,
		syncEnabled: syncEnabled,
		localIPs:    quicksync.GetLocalIPs(),
		status:      "",
	}
}

func Create(nodeStore *nodes.Store, syncEnabled bool) {
	p := tea.NewProgram(initialModel(nodeStore, syncEnabled))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func (m model) formatState() string {
	return fmt.Sprintf(
		"Current Tab: %d | Total tabs: %d | Current IP: %v | Sync: %t | Nodes: %d",
		tab.CurrentTabID, len(tab.Tabs), m.localIPs, m.syncEnabled, m.nodeStore.Count(),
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
			fmt.Print(m.subChoices[m.cursor])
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
	}

	s := m.formatState() + "\n\n" + body
	if m.status != "" {
		s += "\nStatus: " + m.status + "\n"
	}

	v := tea.NewView(s)
	// v.AltScreen = true
	return v
}
