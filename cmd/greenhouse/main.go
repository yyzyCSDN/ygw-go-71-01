package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8090", "listen address")
	dir := flag.String("dir", "./data", "data directory")
	flag.Parse()
	cfg := Config{Addr: *addr, DataDir: *dir}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	application := startup(cfg)
	defer application.Close()
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           application.Mux(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("greenhouse listening on %s", cfg.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}
