package main

import (
	"fmt"
	"strings"

	"browser/quo/logger"
	"browser/quo/nodes"
	"browser/quo/quicksync"
	"browser/quo/settings"
	"browser/quo/tab"
	"browser/quo/ui"
	"browser/quo/webpages"
)

var ConfigDir string = "data/json_configs"
var CacheDir string = "data/cache"

func main() {
	file, err := logger.Init(CacheDir)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	logger.Log.Info("Starting Browser")

	// initial prints
	asciiName := `------------------------ __ _ _   _  ___ -------------------------
----------------------- / _* | | | |/ _ \ ------------------------
---------------------- | (_| | |_| | (_) | -----------------------
----------------------- \__, |\__,_|\___/ ------------------------
-------------------------- |_| -----------------------------------
`
	fmt.Println(strings.ReplaceAll(asciiName, "-", " "))

	// load settings
	settingsStore := settings.New(ConfigDir)
	if err := settingsStore.Load(); err != nil {
		logger.Log.Error("Failed to load webpages", "error", err)
	}

	// loading nodes
	nodeStore := nodes.New(ConfigDir)
	if err := nodeStore.Load(); err != nil {
		logger.Log.Error("Failed to load nodes", "error", err)
	}

	pages := webpages.New("webpages/pages_data", CacheDir)
	if err := pages.LoadAll(); err != nil {
		logger.Log.Error("Failed to load webpages", "error", err)
	}

	// quick-sync
	allSettings := settingsStore.Read()
	quicksync.Init(nodeStore, quicksync.Options{
		Sync:         allSettings.Sync,
		SendNodes:    allSettings.SendNodes,
		ReceiveNodes: allSettings.ReceiveNodes,
	})
	defer quicksync.Cleanup()
	quicksync.RecvFrom()

	// starting a tab
	tab.NewTab()

	// user I/O
	// go func() {
	// 	// ReadWebpagesFolder(0, 10)
	// 	HelpMenu(pages, nodeStore)
	// }()
	// <-shutdown
	ui.Create(nodeStore, settingsStore)

	logger.Log.Info("Closing Browser")
}
