package main

import (
	"fmt"
	"strings"

	"browser/quo/logger"
	"browser/quo/nodes"
	"browser/quo/tab"
	"browser/quo/webpages"
)

var shutdown = make(chan struct{})
var ConfigDir string = "data/json_configs"
var CacheDir string = "data/cache"
var ReceiverStarted bool = false

func BrowserState(nodeStore *nodes.Store) {
	// ip, err := GetIPToUse()
	// if err != nil {
	// 	fmt.Printf("Error getting addresses: %v\n", err)
	// 	return
	// }

	fmt.Printf("Current Tab: %d | Total tabs: %d | Current IP: %v | Receiver Started: %t | Nodes: %d\n",
		tab.CurrentTabID, len(tab.Tabs), "ip", ReceiverStarted, nodeStore.Count())
}
func QuitBrowser() {
	//  When the channel(pipe) is closed, it signals each tab and closes active host.
	//  After this it returns and the HelpMessage loop ends, which closes of the last goroutine and leads to a graceful shutdown
	close(shutdown)
	tab.Tabs = nil
}

func main() {
	file, err := logger.Init(CacheDir)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	logger.Log.Info("Starting Browser")

	// start a common winsock for the whole software
	InitWinsock()
	defer CleanupWinsock()

	// initial prints
	asciiName := `
------------------------ __ _ _   _  ___ -------------------------
----------------------- / _* | | | |/ _ \ ------------------------
---------------------- | (_| | |_| | (_) | -----------------------
----------------------- \__, |\__,_|\___/ ------------------------
-------------------------- |_| -----------------------------------
`
	fmt.Println(strings.ReplaceAll(asciiName, "-", " "))

	// load settings and files
	LoadSettings()

	// the quick-sync receiver
	RecvFrom()

	// starting a tab
	tab.Init(shutdown)
	tab.NewTab()

	pages := webpages.New("webpages/pages_data", CacheDir)
	if err := pages.LoadAll(); err != nil {
		logger.Log.Error("Failed to load webpages", "error", err)
	}

	// loading nodes
	nodeStore := nodes.New(ConfigDir)
	if err := nodeStore.Load(); err != nil {
		logger.Log.Error("Failed to load nodes", "error", err)
	}

	// show the browser state
	BrowserState(nodeStore)
	fmt.Println()

	// user I/O
	go func() {
		// ReadWebpagesFolder(0, 10)
		HelpMenu(pages, nodeStore)
	}()
	<-shutdown

	logger.Log.Info("Closing Browser")
}
