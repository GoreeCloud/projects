package main

import (
	"flag"
	"fmt"
	"github.com/GoreeCloud/projects/internal/preview"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	enable := flag.Bool("synthetic-preview", false, "enable temporary synthetic workspace only")
	web := flag.String("web", "web/dist", "built web directory")
	port := flag.Int("port", 8765, "loopback port")
	flag.Parse()
	if !*enable {
		log.Fatal("Live mode unavailable; explicit synthetic preview required")
	}
	if *port < 1024 || *port > 65535 {
		log.Fatal("Invalid port")
	}
	if _, err := os.Stat(filepath.Join(*web, "index.html")); err != nil {
		log.Fatal("Build web first")
	}
	api := preview.Handler(preview.New())
	mux := http.NewServeMux()
	mux.Handle("/v1/", api)
	mux.Handle("/healthz", api)
	mux.Handle("/", http.FileServer(http.Dir(*web)))
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr && r.Host != fmt.Sprintf("localhost:%d", *port) {
			http.Error(w, "Invalid host", 400)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})}
	log.Print("Synthetic development preview only; do not enter real project data.")
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
