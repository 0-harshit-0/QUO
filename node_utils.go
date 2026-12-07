package main

import (
	"browser/quo/logger"
	"encoding/json"
	"os"
)

type nodeJson struct {
	Addr         string `json:"addr"`
	Port         int    `json:"port"`
	CheckedCount int    `json:"checked_count"`
}

var AllNodes []nodeJson

func LoadNodes() {
	logger.Log.Info("Loading Nodes Config File")

	nodes, err := ReadJson[[]nodeJson](ConfigDir + "/nodes.json")
	if err != nil {
		logger.Log.Error("Error loading nodes", "error", err)
		return
	}

	for _, n := range nodes {
		if n.CheckedCount < 6 {
			AllNodes = append(AllNodes, n)
		}
	}

	// return AllNodes
}

func UpdateNodes(ip string, port int) {
	newNode := nodeJson{
		Addr:         ip,
		Port:         port,
		CheckedCount: 0,
	}

	AllNodes = append(AllNodes, newNode)
}

func SaveNodes() {
	path := ConfigDir + "/nodes.json"

	// write back to file
	out, err := json.MarshalIndent(AllNodes, "", "  ")
	if err != nil {
		logger.Log.Error("Error saving nodes", "error", err)
		return
	}

	logger.Log.Info("Saving nodes")
	os.WriteFile(path, out, 0644)
}
