package ui

import (
	"browser/quo/nodes"
	"browser/quo/quicksync"
	"browser/quo/settings"
	"browser/quo/tab"
	"browser/quo/webpages"
	"fmt"
	"os"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

type screen int

const (
	screenMain screen = iota
	screenSwitchTab
	screenWebpageSearch
	screenSettings
)

type model struct {
	choices       []string
	subChoices    []int
	selected      int
	settingsStore *settings.Store
	nodeStore     *nodes.Store
	tabStore      *tab.Store
	webpageStore  *webpages.Store
	localIPs      []string
	status        string
	screen        screen
	input         string
	cursor        int
}

func initialModel(settingsStore *settings.Store, nodeStore *nodes.Store, tabStore *tab.Store, webpageStore *webpages.Store) model {
	return model{
		choices: []string{
			"Quit",
			"New tab",
			"Switch tab",
			"Close current tab",
			"Search Webpages",
			"Close Webpage",
			// "Sync Nodes",
			// "Settings",
		},
		subChoices:    []int{},
		selected:      -1,
		settingsStore: settingsStore,
		nodeStore:     nodeStore,
		tabStore:      tabStore,
		webpageStore:  webpageStore,
		localIPs:      quicksync.GetLocalIPs(),
		status:        "",
	}
}

func Create(settingsStore *settings.Store, nodeStore *nodes.Store, tabStore *tab.Store, webpageStore *webpages.Store) {
	p := tea.NewProgram(initialModel(settingsStore, nodeStore, tabStore, webpageStore))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func (m *model) cursorUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}
func (m *model) cursorDown(maxCursorLen int) {
	if m.cursor < maxCursorLen-1 {
		m.cursor++
	}
}
func (m *model) clearStatusChoices() {
	m.status = ""
	m.cursor = 0
}
func (m *model) resetScreenToMain() {
	m.clearStatusChoices()
	m.subChoices = m.subChoices[:0]
	m.screen = screenMain
	m.input = ""
}
func (m model) formatState() string {
	return fmt.Sprintf(
		"Current Tab: %d | Total tabs: %d | Current IP: %v | Sync: %t | Nodes: %d",
		m.tabStore.GetCurrentTabId(), len(m.tabStore.GetAllTabs()), m.localIPs, m.settingsStore.Read().Sync, m.nodeStore.Count(),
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
			m.tabStore.CloseAllTabs()
			return m, tea.Quit
		case "up", "w":
			m.cursorUp()
		case "down", "s":
			m.cursorDown(len(m.choices))
		case "enter", "space":
			switch m.choices[m.cursor] {
			case "Quit":
				m.tabStore.CloseAllTabs()
				return m, tea.Quit
			case "New tab":
				m.tabStore.NewTab()
			case "Switch tab":
				for _, tab := range m.tabStore.GetAllTabs() {
					m.subChoices = append(m.subChoices, tab.ID)
				}
				if len(m.subChoices) == 0 {
					m.status = "No Tab Open"
				} else {
					m.screen = screenSwitchTab
					m.clearStatusChoices()
				}
			case "Close current tab":
				m.tabStore.CloseTab(m.tabStore.GetCurrentTabId())
			case "Search Webpages":
				m.screen = screenWebpageSearch
				m.clearStatusChoices()
			case "Close Webpage":
				t := m.tabStore.GetCurrentTab()
				if t == nil {
					m.status = "No tab open"
				} else if t.Page == "" {
					m.status = "No webpage open on current tab"
				} else if err := t.ClosePage(); err != nil {
					m.status = fmt.Sprintf("Failed to close webpage: %v", err)
				} else {
					m.status = "Webpage closed"
				}
			case "Settings":
				m.subChoices = []int{1, 2, 3, 4}
				if len(m.subChoices) == 0 {
					m.status = "Settings Not Available"
				} else {
					m.screen = screenSettings
					m.clearStatusChoices()
				}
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
			m.resetScreenToMain()
		case "up", "w":
			m.cursorUp()
		case "down", "s":
			m.cursorDown(len(m.subChoices))
		case "enter", "space":
			m.tabStore.SwitchTab(m.subChoices[m.cursor])
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}
func (m model) updateWebpageSearch(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.resetScreenToMain()
		case "backspace":
			if len(m.input) > 0 {
				runes := []rune(m.input)
				m.input = string(runes[:len(runes)-1])
			}
		case "enter":
			name := m.input
			if name == "" {
				m.status = "Enter a site name"
				return m, nil
			}

			t := m.tabStore.GetCurrentTab()
			if t == nil {
				m.status = "No tab open — create a tab first"
				return m, nil
			}

			var target webpages.Webpage
			found := false
			for _, p := range m.webpageStore.Read() {
				if p.Name == name {
					target = p
					found = true
					break
				}
			}
			if !found {
				m.status = "Webpage not found: " + name
				return m, nil
			}

			if err := t.OpenPage(target.Name, target.Path); err != nil {
				m.status = fmt.Sprintf("Failed to open %s: %v", target.Name, err)
				return m, nil
			}

			if err := m.webpageStore.UpdateHistory(target.Name); err != nil {
				m.status = fmt.Sprintf("Opened %s (history save failed: %v)", target.Name, err)
				return m, nil
			}

			m.resetScreenToMain()
			m.status = fmt.Sprintf("Opened %s on tab %d", target.Name, t.ID)
		default:
			key := msg.String()
			if utf8.RuneCountInString(key) == 1 {
				m.input += key
			}
		}
	}

	return m, nil
}
func (m model) updateSettings(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		case "esc":
			m.resetScreenToMain()
		case "up", "w":
			m.cursorUp()
		case "down", "s":
			m.cursorDown(len(m.subChoices))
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

		t := m.tabStore.GetTabById(id)
		if t == nil {
			continue
		}
		if t.Page != "" {
			s += fmt.Sprintf("%s %d - %s\n", cursor, t.ID, t.Page)
		} else {
			s += fmt.Sprintf("%s %d - Available\n", cursor, t.ID)
		}
	}

	s += "\nUse arrow keys to navigate. ENTER to select and press ESC to go back.\n"
	return s
}
func (m model) viewWebpageSearch() string {
	history := m.webpageStore.ReadHistory()
	allPages := m.webpageStore.Read()

	s := "History:\n"

	if len(history) == 0 {
		s += "  (no pages in history)\n"
	} else {
		for _, p := range history {
			if p.Name == "" {
				continue
			}
			s += fmt.Sprintf(" %d %s\n", p.ID, p.Name)
		}
	}

	s += "\nAvailable Pages:\n"

	if len(allPages) == 0 {
		s += "  (no pages available)\n"
	} else {
		for _, p := range allPages {
			if p.Name == "" {
				continue
			}
			s += fmt.Sprintf(" %d %s\n", p.ID, p.Name)
		}
	}

	s += fmt.Sprintf("\nSite name: %s_", m.input)
	s += "\n\nType a site name, press ENTER to open, or ESC to go back.\n"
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
			m.tabStore.CloseAllTabs()
			return m, tea.Quit
		}

		switch m.screen {
		case screenMain:
			return m.updateMain(msg)
		case screenSwitchTab:
			return m.updateSwitchTab(msg)
		case screenWebpageSearch:
			return m.updateWebpageSearch(msg)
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
	case screenWebpageSearch:
		body = m.viewWebpageSearch()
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
