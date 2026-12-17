//go:build linux || darwin

package quicksync

import (
	"net"

	"browser/quo/logger"
)

var conn *net.UDPConn

func initPlatform() {}

func cleanupPlatform() {
	if conn != nil {
		conn.Close()
		conn = nil
	}
}

func GetLocalIPs() []string {
	var ips []string

	interfaces, err := net.Interfaces()
	if err != nil {
		return ips
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			ip = ip.To4()
			if ip == nil {
				continue
			}

			ips = append(ips, ip.String())
		}
	}

	return ips
}

func openSocket() error {
	addr := &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: recvPort,
	}

	c, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}

	conn = c
	return nil
}

func sendPacket(dstPort int, dstAddr, msg string) {
	if conn == nil {
		return
	}

	ip := net.ParseIP(dstAddr)
	if ip == nil {
		logger.Log.Error("Invalid IPv4 address", "addr", dstAddr)
		return
	}

	addr := &net.UDPAddr{
		IP:   ip,
		Port: dstPort,
	}

	logger.Log.Info("Sending a packet...", "port", dstPort, "addr", dstAddr, "data", msg)

	if _, err := conn.WriteToUDP([]byte(msg), addr); err != nil {
		logger.Log.Error("Not able to send packet", "error", err)
	}
}

func recvLoop() {
	buf := make([]byte, 2048)

	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			logger.Log.Error("Error receiving data", "error", err)
			return
		}

		recvFromIP := addr.IP.String()
		recvData := string(buf[:n])

		logger.Log.Info("Received a packet...",
			"port", recvPort,
			"addr", recvFromIP,
			"data_size", n,
		)

		processRecvData(recvFromIP, recvData)
	}
}
