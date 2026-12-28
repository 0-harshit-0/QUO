package tab

// import (
// 	"context"
// 	"fmt"
// 	"net"
// 	"net/http"
// 	"os"
// 	"time"
//
// 	"browser/quo/logger"
// )
//
// func startHost(path string, name string, port uint16) (*http.Server, error) {
// 	logger.Log.Info("Starting Server")
//
// 	info, err := os.Stat(path)
// 	if err != nil {
// 		logger.Log.Error("Trouble starting the Host", "error", err)
// 		return nil, err
// 	}
// 	if !info.IsDir() {
// 		return nil, fmt.Errorf("path is not a directory: %s", path)
// 	}
//
// 	mux := http.NewServeMux()
// 	mux.Handle("/", http.FileServer(http.Dir(path)))
//
// 	addr := fmt.Sprintf(":%d", port)
// 	srv := &http.Server{
// 		Addr:    addr,
// 		Handler: mux,
// 	}
//
// 	ln, err := net.Listen("tcp", addr)
// 	if err != nil {
// 		logger.Log.Error("Trouble listening", "error", err)
// 		return nil, err
// 	}
//
// 	logger.Log.Info("Serving host", "name", name, "addr", addr)
// 	fmt.Printf("Serving %s at http://localhost%s\n", name, addr)
//
// 	go func() {
// 		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
// 			logger.Log.Error("Trouble starting the Host", "error", err)
// 		}
// 	}()
//
// 	return srv, nil
// }
//
// func (t *Tab) CloseHost() {
// 	if t == nil || !t.Serving {
// 		return
// 	}
//
// 	logger.Log.Info("Closing", "port", t.Port)
// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()
//
// 	if err := t.server.Shutdown(ctx); err != nil {
// 		logger.Log.Error("trouble shutting down", "error", err)
// 	}
//
// 	t.server = nil
// 	t.Serving = false
// }
