package main

//
// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strconv"
// 	"strings"
//
// 	"browser/quo/logger"
// 	"browser/quo/nodes"
// 	"browser/quo/quicksync"
// 	"browser/quo/tab"
// 	"browser/quo/webpages"
// )
//
// var reader = bufio.NewReader(os.Stdin)
//
// func sInput() string {
// 	line, err := reader.ReadString('\n')
// 	if err != nil {
// 		fmt.Println("Error reading input:", err)
// 	}
// 	return strings.TrimSpace(line)
// }
//
// func nInput() int {
// 	var input int
// 	_, err := fmt.Scanln(&input)
// 	if err != nil {
// 		fmt.Println("Error reading input:", err)
// 		return 0
// 	}
//
// 	return input
// }
//
// func printInRows(rows int, msgs []string) {
// 	cols := (len(msgs) + rows - 1) / rows
// 	for r := 0; r < rows; r++ {
// 		if r%3 == 0 {
// 			fmt.Println()
// 		}
// 		for c := 0; c < cols; c++ {
// 			i := c*rows + r
// 			if i < len(msgs) {
// 				if len(msgs[i]) == 0 {
// 					fmt.Printf("%-25s", fmt.Sprintf(""))
// 				} else {
// 					fmt.Printf("%-25s", fmt.Sprintf("%d - %s", i, msgs[i]))
// 				}
// 			}
// 		}
// 		fmt.Println()
// 	}
// }
//
// func HelpMenu(pages *webpages.Store, nodeStore *nodes.Store) {
// 	msgs := []string{
// 		0:  "Quit",
// 		1:  "Browser commands",
// 		2:  "Browser state",
// 		3:  "New tab",
// 		4:  "Switch tab",
// 		5:  "Close current tab",
// 		6:  "Search Webpages",
// 		7:  "Close Webpage",
// 		8:  "",
// 		9:  "Sync Nodes",
// 		10: "Refresh Node List",
// 		11: "",
// 		"Settings",
// 	}
// 	printInRows(6, msgs)
//
// 	for {
// 		// input
// 		fmt.Print("\nEnter command: ")
// 		input := nInput()
//
// 		// clearScreen()
//
// 		logger.Log.Info("Input command", "command", input)
//
// 		switch input {
// 		case 0:
// 			fmt.Println("ta! ta!")
// 			QuitBrowser()
// 			return
// 		case 1:
// 			BrowserState(nodeStore)
// 		case 2:
// 			printInRows(6, msgs)
// 		case 3:
// 			tab.NewTab()
// 		case 4:
// 			fmt.Println("Available Tabs: ")
// 			// show the user if the tab is already serving something. Its still switchable!
// 			for _, tabData := range tab.Tabs {
// 				if tabData.Serving {
// 					fmt.Printf("%d - Running a host on %d\n", tabData.ID, tabData.Port)
// 				} else {
// 					fmt.Printf("%d - Available\n", tabData.ID)
// 				}
// 			}
//
// 			fmt.Print("\nTab Id: ")
// 			switchTabID := nInput()
// 			tab.SwitchTab(switchTabID)
// 		case 5:
// 			tab.CloseTab(tab.CurrentTabID)
// 		case 6:
// 			if err := pages.LoadHistory(); err != nil {
// 				logger.Log.Error("Failed to load history", "error", err)
// 			}
// 			currentTab := tab.GetCurrentTab()
//
// 			fmt.Println("Last Visited: ")
// 			pages.List()
//
// 			searchIndex := 1
//
// 			for {
// 				fmt.Print("\nSearch query (use -y {id} to open the page or -n to go back): ")
// 				searchQuery := strings.TrimSpace(sInput())
// 				parts := strings.Fields(searchQuery)
//
// 				if len(parts) == 0 {
// 					continue
// 				}
//
// 				if strings.HasPrefix(parts[0], "-y") {
// 					if len(parts) > 1 {
// 						n, err := strconv.Atoi(parts[1])
// 						if err != nil {
// 							fmt.Println("invalid number")
// 							continue
// 						}
// 						searchIndex = n
// 					}
// 					break
// 				} else if strings.HasPrefix(parts[0], "-n") {
// 					searchIndex = 0
// 					break
// 				}
//
// 				pages.Search(searchQuery)
// 				pages.List()
// 			}
//
// 			if searchIndex != 0 {
// 				if currentTab == nil {
// 					fmt.Println("No open tab. Open a tab first.")
// 					continue
// 				}
//
// 				page, ok := pages.Get(searchIndex - 1)
// 				if !ok {
// 					fmt.Println("Webpage not found")
// 					continue
// 				}
//
// 				completed := make(chan bool)
// 				currentTab.Command <- tab.Command{
// 					Action:    "start_server",
// 					PageName:  page.Name,
// 					PagePath:  page.Path,
// 					Completed: completed,
// 				}
// 				<-completed
//
// 				if err := pages.UpdateHistory(page.Name); err != nil {
// 					fmt.Println(err)
// 				}
// 			}
// 		case 7:
// 			tab.GetCurrentTab().CloseHost()
// 		case 9:
// 			quicksync.SyncNodes()
// 		case len(msgs) - 1:
// 			ListSettings()
//
// 			for {
// 				fmt.Print("\nSelect the setting ID to update (0 to go back): ")
// 				settingId := nInput()
//
// 				if settingId == 0 {
// 					break
// 				}
//
// 				UpdateSetting(settingId)
// 				ListSettings()
// 			}
// 		default:
// 			fmt.Println("Unknown command")
// 		}
//
// 		fmt.Println()
// 	}
// }
