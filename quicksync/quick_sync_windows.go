//go:build windows

package quicksync

import (
	"fmt"
	"net"
	"unsafe"

	"browser/quo/logger"

	"golang.org/x/sys/windows"
)

var (
	winSocket   windows.Handle
	socketReady bool
	wsaStarted  bool
)

func initPlatform() {
	var wsa windows.WSAData
	if err := windows.WSAStartup(uint32(0x202), &wsa); err != nil {
		logger.Log.Error("WSAStartup failed", "error", err)
		return
	}
	wsaStarted = true
}

func cleanupPlatform() {
	if socketReady {
		windows.Closesocket(winSocket)
		socketReady = false
	}
	if wsaStarted {
		windows.WSACleanup()
		wsaStarted = false
	}
}

func openSocket() error {
	sock, err := windows.Socket(
		windows.AF_INET,
		windows.SOCK_DGRAM,
		windows.IPPROTO_UDP,
	)
	if err != nil {
		return err
	}

	addr := &windows.SockaddrInet4{
		Port: recvPort,
		Addr: [4]byte{0, 0, 0, 0}, // INADDR_ANY
	}
	if err := windows.Bind(sock, addr); err != nil {
		windows.Closesocket(sock)
		return err
	}

	winSocket = sock
	socketReady = true
	return nil
}

func GetLocalIPs() []string {
	var ips []string
	var size uint32

	err := windows.GetAdaptersAddresses(
		windows.AF_INET,
		windows.GAA_FLAG_SKIP_ANYCAST|
			windows.GAA_FLAG_SKIP_MULTICAST|
			windows.GAA_FLAG_SKIP_DNS_SERVER,
		0,
		nil,
		&size,
	)
	if err != windows.ERROR_BUFFER_OVERFLOW {
		logger.Log.Error("GetAdaptersAddresses size lookup failed", "error", err)
		return ips
	}
	if size == 0 {
		return ips
	}

	buf := make([]byte, size)
	addr := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))

	err = windows.GetAdaptersAddresses(
		windows.AF_INET,
		windows.GAA_FLAG_SKIP_ANYCAST|
			windows.GAA_FLAG_SKIP_MULTICAST|
			windows.GAA_FLAG_SKIP_DNS_SERVER,
		0,
		addr,
		&size,
	)
	if err != nil {
		logger.Log.Error("GetAdaptersAddresses failed", "error", err)
		return ips
	}

	for aa := addr; aa != nil; aa = aa.Next {
		for ua := aa.FirstUnicastAddress; ua != nil; ua = ua.Next {
			sa := (*windows.RawSockaddrInet4)(unsafe.Pointer(ua.Address.Sockaddr))
			if sa.Family == windows.AF_INET {
				ipBytes := sa.Addr
				ip := fmt.Sprintf("%d.%d.%d.%d",
					ipBytes[0],
					ipBytes[1],
					ipBytes[2],
					ipBytes[3],
				)
				ips = append(ips, ip)
			}
		}
	}

	return ips
}

func sendPacket(dstPort int, dstAddr, msg string) {
	if !socketReady {
		return
	}

	ip := net.ParseIP(dstAddr)
	if ip == nil {
		logger.Log.Error("Invalid IPv4 address", "addr", dstAddr)
		return
	}

	ip4 := ip.To4()
	if ip4 == nil {
		logger.Log.Error("Invalid IPv4 address", "addr", dstAddr)
		return
	}

	addr := &windows.SockaddrInet4{
		Port: dstPort,
		Addr: [4]byte{ip4[0], ip4[1], ip4[2], ip4[3]},
	}

	logger.Log.Info("Sending a packet...", "port", dstPort, "addr", dstAddr, "data", msg)

	if err := windows.Sendto(winSocket, []byte(msg), 0, addr); err != nil {
		logger.Log.Error("Send error", "error", err)
	}
}

func recvLoop() {
	buf := make([]byte, 2048)

	for {
		n, from, err := windows.Recvfrom(winSocket, buf, 0)
		if err != nil {
			logger.Log.Error("Recv error", "error", err)
			return
		}

		fromAddr, ok := from.(*windows.SockaddrInet4)
		if !ok {
			logger.Log.Error("Not an IPv4 address")
			return
		}

		recvFromIP := fmt.Sprintf("%d.%d.%d.%d",
			fromAddr.Addr[0],
			fromAddr.Addr[1],
			fromAddr.Addr[2],
			fromAddr.Addr[3],
		)
		recvData := string(buf[:n])

		logger.Log.Info("Received a packet...", "port", recvPort, "addr", recvFromIP, "data_size", n)

		processRecvData(recvFromIP, recvData)
	}
}
