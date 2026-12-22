// @title           EventEase API
// @version         1.0
// @description     REST API for managing events using Golang and PostgreSQL.
// @host            localhost:8080
// @BasePath        /
// @schemes         http
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"eventease/config"
	_ "eventease/docs"
	"eventease/routes"
)

func main() {
	log.Println("[APP] Starting EventEase backend server...")

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[CONFIG ERROR] %v", err)
	}

	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatalf("[DB ERROR] %v", err)
	}

	if err := config.SeedSampleEvents(db); err != nil {
		log.Fatalf("[SEED ERROR] %v", err)
	}

	router := routes.SetupRouter(db)
	address := ":" + cfg.ServerPort

	server := &http.Server{
		Addr:              address,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("[APP] EventEase API listening on http://localhost:%s", cfg.ServerPort)
		log.Printf("[APP] Health Check: http://localhost:%s/health", cfg.ServerPort)
		log.Printf("[APP] Events API:   http://localhost:%s/api/events", cfg.ServerPort)
		log.Printf("[APP] Swagger UI:   http://localhost:%s/swagger/index.html", cfg.ServerPort)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[SERVER ERROR] %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[APP] Shutting down EventEase server gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("[SERVER ERROR] Forced shutdown: %v", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	log.Println("[APP] Server stopped cleanly.")
}

