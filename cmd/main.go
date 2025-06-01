package main

import (
	"context"
	"homework_4/internal/controller"
	"homework_4/internal/datasource/cache"
	"homework_4/pkg"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

const (
	capacity        = 3
	shutdownTimeout = 5 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var cacheImpl pkg.Cache = pkg.NewLRUCache(capacity)
	ds := cache.New(cacheImpl)
	ctrl := controller.New(ds)

	http.HandleFunc("/cache/set", ctrl.SetHandler)
	http.HandleFunc("/cache/get", ctrl.GetHandler)

	server := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: shutdownTimeout,
	}

	go func() {
		log.Println("Starting server on :8080")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server ListenandServe : %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server Shutdown Failed: %+v", err)
	}

	log.Println("Server exited properly")
}
