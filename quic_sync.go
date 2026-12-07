package main
//
// import (
// 	"browser/quo/logger"
// 	"context"
// 	"crypto/rand"
// 	"crypto/rsa"
// 	"crypto/tls"
// 	"crypto/x509"
// 	"crypto/x509/pkix"
// 	"encoding/pem"
// 	"errors"
// 	"fmt"
// 	"io"
// 	"math/big"
// 	"net"
// 	"os/exec"
// 	"strconv"
// 	"strings"
// 	"time"
//
// 	"github.com/quic-go/quic-go"
// )
//
// var recvPort int = 49152
// var tr *quic.Transport = nil
//
// // all the local IPs
// func GetAllIPs() {
// 	// 1. Get the list of interfaces
// 	interfaces, err := net.Interfaces()
// 	if err != nil {
// 		fmt.Println("Error fetching interfaces:", err)
// 		return
// 	}
//
// 	for _, iface := range interfaces {
// 		// Print interface name (e.g., eth0, lo, wlan0)
// 		fmt.Printf("Interface: %s\n", iface.Name)
//
// 		// 2. Get addresses specifically for THIS interface
// 		addrs, err := iface.Addrs()
// 		if err != nil {
// 			fmt.Printf("  Error getting addresses: %v\n", err)
// 			continue
// 		}
//
// 		// 3. List all IPs bound to it
// 		for _, addr := range addrs {
// 			ipNet, ok := addr.(*net.IPNet)
// 			if !ok {
// 				continue
// 			}
//
// 			//  Get the mask sizing (ones = current prefix, bits = total size 32 or 128)
// 			// ones, bits := ipNet.Mask.Size()
//
// 			fmt.Printf("  -> IP Address: %s | MASK: %s\n", addr.String(), ipNet.Mask)
// 		}
// 		fmt.Println()
// 	}
// }
// func GetIPToUse() (string, error) {
// 	logger.Log.Info("Finding temporary IPv6")
//
// 	// Query the system routing binary for the IP address attributes
// 	cmd := exec.Command("ip", "-6", "addr", "show", "dev", "wlp44s0")
// 	output, err := cmd.Output()
// 	if err != nil {
// 		logger.Log.Error("Error executing command", "error", err)
// 		// fmt.Println("Error executing command:", err)
// 		return "", errors.New("Something Went Wrong. Make sure it has admin privileges")
// 	}
//
// 	lines := strings.Split(string(output), "\n")
// 	for _, line := range lines {
// 		// Clean line whitespace and search for the IP definitions
// 		line = strings.TrimSpace(line)
// 		if strings.HasPrefix(line, "inet6 ") {
// 			fields := strings.Fields(line)
// 			ipAndMask := fields[1]
//
// 			if strings.Contains(line, "temporary") {
// 				return ipAndMask, nil
// 			}
//
// 			// Evaluate system flags tagged at the end of the line
// 			// if strings.Contains(line, "temporary") {
// 			// 	fmt.Printf("[TEMPORARY PRIVACY IP] -> %s\n", ipAndMask)
// 			// } else if strings.Contains(line, "mngtmpaddr") || strings.Contains(line, "noprefixroute") {
// 			// 	fmt.Printf("[STABLE GLOBAL IP]    -> %s\n", ipAndMask)
// 			// } else if strings.Contains(line, "scope link") {
// 			// 	fmt.Printf("[LINK-LOCAL IP]       -> %s\n", ipAndMask)
// 			// }
// 		}
// 	}
//
// 	logger.Log.Error("Temporary IPv6 Not Found. Either enable that or change the browser setting and restart.")
// 	return "", errors.New("Temporary IPv6 Not Found. Either enable that or change the browser setting and restart.")
// }
//
// func CreateTransport() {
// 	if !Settings.Sync {
// 		logger.Log.Info("Sync is disabled")
// 		fmt.Println("Sync is disabled")
// 		return
// 	}
//
// 	// setup single UDP transport
// 	udpConn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: recvPort})
// 	if err != nil {
// 		logger.Log.Error("Transport did not initialize", "error", err)
// 		fmt.Print(err)
// 	}
//
// 	tr = &quic.Transport{
// 		Conn: udpConn,
// 	}
// }
//
// func generateServerTLSConfig() (*tls.Config, error) {
// 	// self-signed TLS certificate for QUIC (QUIC requires TLS 1.3)
// 	// not for production use
// 	logger.Log.Info("Generating Certificate")
//
// 	// Generate an RSA private key
// 	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
// 	if err != nil {
// 		logger.Log.Error("Failed to generate private key", "error", err)
// 		return nil, fmt.Errorf("failed to generate private key: %w", err)
// 	}
//
// 	// Define the certificate template and create certificate
// 	template := x509.Certificate{
// 		SerialNumber: big.NewInt(1),
// 		Subject: pkix.Name{
// 			Organization: []string{"QUO In-Memory Temporary Cert"},
// 		},
// 		NotBefore:             time.Now(),
// 		NotAfter:              time.Now().Add(24 * time.Hour), // Valid for 24 hours
// 		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
// 		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
// 		BasicConstraintsValid: true,
// 	}
//
// 	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
// 	if err != nil {
// 		logger.Log.Error("Failed to create certificate", "error", err)
// 		return nil, fmt.Errorf("failed to create certificate: %w", err)
// 	}
//
// 	// Encode the certificate and key into PEM format and load it in-memory
// 	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
// 	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
//
// 	cert, err := tls.X509KeyPair(certPEM, keyPEM)
// 	if err != nil {
// 		logger.Log.Error("Failed to load x509 key pair", "error", err)
// 		return nil, fmt.Errorf("failed to load x509 key pair: %w", err)
// 	}
//
// 	return &tls.Config{
// 		Certificates: []tls.Certificate{cert},
// 		NextProtos:   []string{"quic-echo-example"},
// 	}, nil
// }
// func generateClientTLSConfig() *tls.Config {
// 	return &tls.Config{
// 		NextProtos: []string{"quic-echo"},
//
// 		// InSecureSkipVerify is required for self-signed development certs
// 		// WARNING: Do not use this in production!
// 		InsecureSkipVerify: true,
// 	}
// }
//
// // sender utilities
// func send(stream *quic.Stream, payload string) {
// 	_, err := stream.Write([]byte(payload))
// 	if err != nil {
// 		logger.Log.Error("Write error", "error", err)
// 	}
//
// 	// ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second) // 3s handshake timeout
// 	// defer cancel()
//
// 	// tlsConfig := generateClientTLSConfig()
//
// 	// conn, err := tr.Dial(ctx, ip, tlsConfig, nil)
// 	// if err != nil {
// 	// 	logger.Log.Error("Dialer did not initialize", "error", err)
// 	// 	fmt.Print(err)
// 	// }
//
// 	// stream, err := conn.OpenStream()
// 	// if err != nil {
// 	// 	logger.Log.Error("Stream did not open", "error", err)
// 	// 	fmt.Print(err)
// 	// }
// }
//
// // receiver utilities
// func recv(listener *quic.Listener) {
// 	for {
// 		// Accept connection: This blocks until the QUIC/TLS handshake finishes
// 		conn, err := listener.Accept(context.Background())
// 		if err != nil {
// 			logger.Log.Error("Listener did not accept connection", "error", err)
// 			continue
// 		}
//
// 		logger.Log.Info("New connection made")
//
// 		// Pass the established connection to a handler
// 		go handleConn(conn)
// 	}
// }
// func handleConn(conn *quic.Conn) {
// 	for {
// 		stream, err := conn.AcceptStream(context.Background())
// 		if err != nil {
// 			var appErr *quic.ApplicationError
// 			if errors.As(err, &appErr) {
// 				logger.Log.Info("Client closed connection", "code", appErr.ErrorCode)
// 				return
// 			}
// 			logger.Log.Error("Failed to accept stream", "error", err)
// 			return
// 		}
// 		defer stream.Close()
//
// 		logger.Log.Info("New stream accepted")
//
// 		buf := make([]byte, 1024)
// 		n, err := stream.Read(buf)
// 		if err != nil && err != io.EOF {
// 			logger.Log.Error("Read error", "error", err)
// 			return
// 		}
//
// 		logger.Log.Info("Received data successfully! Now Processing...")
// 		processRecvData(conn.RemoteAddr(), stream, string(buf[:n]))
//
// 		// // Send ack so the client knows it's safe to close
// 		// _, err = stream.Write([]byte("ACK"))
// 		// if err != nil {
// 		// 	logger.Log.Error("Write ack error", "error", err)
// 		// }
// 	}
// }
// func processRecvData(ip net.Addr, steam *quic.Stream, data string) {
// 	substrings := strings.Split(data, ",")
//
// 	if len(substrings) == 0 {
// 		return
// 	}
//
// 	// if sync not allowed the client side will get no connection error and no data (alive but not interested in sharing)
// 	if strings.TrimSpace(substrings[0]) == "1" && Settings.SendNodes {
// 		logger.Log.Info("Sending Nodes", "client IP", ip)
//
// 		var nodes []string
// 		for _, n := range AllNodes {
// 			nodes = append(nodes, fmt.Sprintf("%s:%d", n.Addr, n.Port))
// 		}
//
// 		payload := "n" + "," + strings.Join(nodes, ",") + "," + "0"
// 		// logger.Log.Info("Nodes", "nodes", payload)
// 		send(steam, payload)
//
// 		return
// 	}
//
// 	if strings.TrimSpace(substrings[0]) == "n" && len(substrings) > 2 && Settings.ReceiveNodes {
// 		logger.Log.Info("Receiving Nodes", "client IP", ip)
//
// 		for i := 1; i < len(substrings); i++ {
// 			values := strings.Split(substrings[i], ":")
//
// 			if len(values) != 2 {
// 				continue
// 			}
//
// 			port, err := strconv.Atoi(values[1])
// 			if err != nil {
// 				continue
// 			}
//
// 			UpdateNodes(values[0], port)
// 		}
//
// 		SaveNodes()
// 	}
// }
//
// func Receiver() {
// 	if tr == nil {
// 		return
// 	}
//
// 	logger.Log.Info("Starting Receiver", "port", recvPort)
//
// 	// Generate standard TLS configuration required by QUIC
// 	tlsConfig, err := generateServerTLSConfig()
// 	if err != nil {
// 		fmt.Print(err)
// 	}
//
// 	// Start the QUIC Listener
// 	listener, err := tr.Listen(tlsConfig, nil)
// 	// listener, err := quic.ListenAddr("localhost:49152", tlsConfig, nil)
// 	if err != nil {
// 		logger.Log.Error("Listener did not initialize", "error", err)
// 		fmt.Print(err)
// 	}
//
// 	ReceiverStarted = true
// 	go recv(listener)
// }
