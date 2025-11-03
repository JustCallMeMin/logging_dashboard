package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"logging_dashboard/internal/handler"
	"logging_dashboard/internal/repo"
	"logging_dashboard/internal/router"
	"logging_dashboard/internal/service"
)

func main() {
	var logRepo repo.LogRepo

	dbDSN := os.Getenv("DATABASE_URL")
	if dbDSN == "" {
		maxLogs := 10000
		fmt.Println("Using in-memory repository (set DATABASE_URL to use PostgreSQL)")
		logRepo = repo.NewMemoryRepo(maxLogs)
	} else {
		fmt.Printf("Connecting to PostgreSQL database...\n")
		fmt.Printf("Database URL: postgres://postgres:***@localhost:5432/logging_dashboard\n")
		postgresRepo, err := repo.NewPostgresRepo(dbDSN)
		if err != nil {
			log.Fatalf("Failed to initialize PostgreSQL repository: %v", err)
		}
		defer func() {
			if err := postgresRepo.Close(); err != nil {
				log.Printf("Error closing database connection: %v", err)
			}
		}()
		logRepo = postgresRepo
		fmt.Println("✅ Connected to PostgreSQL")
		fmt.Println("✅ Schema initialized (tables created if needed)")
	}

	logService := service.NewLogService(logRepo)
	streamer := service.NewStreamer(logRepo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go streamer.Run(ctx)

	// Start cleanup job
	retentionDays := 30 // Default: keep logs for 30 days
	if envRetention := os.Getenv("LOG_RETENTION_DAYS"); envRetention != "" {
		if days, err := fmt.Sscanf(envRetention, "%d", &retentionDays); err != nil || days != 1 {
			log.Printf("Invalid LOG_RETENTION_DAYS value, using default: 30 days")
			retentionDays = 30
		}
	}
	
	log.Printf("Log retention policy: %d days (set LOG_RETENTION_DAYS to change)", retentionDays)
	
	// Run cleanup job every 24 hours
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		
		// Run once immediately on startup
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		if count, err := logRepo.CleanupOldLogs(cleanupCtx, retentionDays); err != nil {
			log.Printf("Error cleaning up old logs: %v", err)
		} else if count > 0 {
			log.Printf("Cleaned up %d old log entries (older than %d days)", count, retentionDays)
		}
		cleanupCancel()
		
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Minute)
				if count, err := logRepo.CleanupOldLogs(cleanupCtx, retentionDays); err != nil {
					log.Printf("Error cleaning up old logs: %v", err)
				} else if count > 0 {
					log.Printf("Cleaned up %d old log entries (older than %d days)", count, retentionDays)
				}
				cleanupCancel()
			}
		}
	}()

	logHandler := handler.NewLogHandler(logService, streamer)
	server := router.NewRouter(logHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      server,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		fmt.Printf("Server starting on port %s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	fmt.Println("Server stopped")
}

