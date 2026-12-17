package quicksync

import (
	"fmt"
	"strconv"
	"strings"

	"browser/quo/logger"
	"browser/quo/nodes"
)

const recvPort = 49152

var (
	ReceiverStarted bool
	nodeStore       *nodes.Store
	allowSync       bool
	receiverEnabled bool
)

// Init configures quicksync and runs any platform startup (e.g., WSAStartup on Windows).
func Init(store *nodes.Store, allowSyncSetting, receiverSetting bool) {
	nodeStore = store
	allowSync = allowSyncSetting
	receiverEnabled = receiverSetting
	initPlatform()
}

// Cleanup closes the active socket and runs platform teardown (e.g., WSACleanup on Windows).
func Cleanup() {
	cleanupPlatform()
	ReceiverStarted = false
}

func RecvFrom() bool {
	if !receiverEnabled {
		fmt.Println("Receiver is disabled")
		logger.Log.Info("Receiver is disabled")
		ReceiverStarted = false
		return false
	}

	if err := openSocket(); err != nil {
		logger.Log.Error("Failed to start receiver", "error", err)
		ReceiverStarted = false
		return false
	}

	go recvLoop()

	logger.Log.Info("Receiver started", "port", recvPort)
	ReceiverStarted = true
	return true
}

func SendTo(dstAddr, datatype, data, syncFlag string) error {
	payload := datatype + "," + data + "," + syncFlag
	sendPacket(recvPort, dstAddr, payload)
	return nil
}

func SyncNodes() {
	if !receiverEnabled || !ReceiverStarted || nodeStore == nil {
		fmt.Println("Enable the Receiver first")
		return
	}

	logger.Log.Info("Started Syncing")
	fmt.Println("Syncing in the background...")

	for _, n := range nodeStore.List() {
		sendPacket(n.Port, n.Addr, "1")
	}
}

func processRecvData(ip, data string) {
	substrings := strings.Split(data, ",")
	if len(substrings) == 0 {
		return
	}

	switch strings.TrimSpace(substrings[0]) {
	case "1":
		if !allowSync {
			return
		}

		allNodes := nodeStore.List()
		nodeList := make([]string, 0, len(allNodes))
		for _, n := range allNodes {
			nodeList = append(nodeList, fmt.Sprintf("%s:%d", n.Addr, n.Port))
		}

		logger.Log.Info("Sending Nodes", "addr", ip)
		SendTo(ip, "n", strings.Join(nodeList, ","), "0")

	case "n":
		if len(substrings) <= 2 {
			return
		}

		logger.Log.Info("Receiving Nodes", "addr", ip)
		for i := 1; i < len(substrings)-1; i++ {
			values := strings.Split(substrings[i], ":")
			if len(values) != 2 {
				continue
			}

			port, err := strconv.Atoi(values[1])
			if err != nil {
				continue
			}

			nodeStore.Add(values[0], port)
		}

		if err := nodeStore.Save(); err != nil {
			logger.Log.Error("Failed saving received nodes", "error", err)
		}
	}
}
