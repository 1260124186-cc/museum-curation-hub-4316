package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/museum-curation-hub/internal/api"
	"example.com/museum-curation-hub/internal/archive"
)

func main() {
	address := os.Getenv("CURATION_ADDR")
	if address == "" {
		address = ":18082"
	}
	catalog := archive.NewCatalog(archive.RealClock{})
	server := &http.Server{Addr: address, Handler: api.NewServer(catalog), ReadHeaderTimeout: 5 * time.Second}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		log.Printf("museum curation hub listening on %s", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-signals
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
