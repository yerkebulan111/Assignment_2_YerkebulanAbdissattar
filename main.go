package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Assignment_2_YerkebulanAbdissattar/internal/server"
	"Assignment_2_YerkebulanAbdissattar/internal/store"
	"Assignment_2_YerkebulanAbdissattar/internal/worker"
)

func main() {

	dataStore := store.NewStore[string, string]()
	statsWorker := worker.NewWorker(dataStore)
	httpServer := server.NewServer(dataStore, statsWorker)
	srv := &http.Server{
		Addr:    ":8080",
		Handler: httpServer.Router(),
	}

	statsWorker.Start()

	go func() {
		log.Println("Starting server on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	statsWorker.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
