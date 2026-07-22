package main

import (
	"context"
	"linkstorage/config"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"linkstorage/internal/handler"
	"linkstorage/internal/middleware"
	"linkstorage/internal/repository"
	"linkstorage/internal/service"
)

func main() {
	cfg := config.Load()

	// Поднимаем репу БД
	dbRepo, err := repository.NewPostgresRepository(cfg.DB)
	if err != nil {
		log.Fatalf("Failed to initialize PostgreSQL: %v", err)
	}
	defer dbRepo.Close()

	// Поднимаем репу кэша
	cacheRepo, err := repository.NewRedisRepository(cfg.Redis)
	if err != nil {
		log.Printf("Warning: Failed to initialize Redis: %v", err)
		cacheRepo = nil
	} else {
		defer cacheRepo.Close()
	}

	// Initialize service
	linkService := service.NewLinkService(dbRepo, cacheRepo)

	// Initialize handler
	linkHandler := handler.NewLinkHandler(linkService)

	// Setup routes
	mux := http.NewServeMux()

	mux.HandleFunc("POST /links", linkHandler.CreateLink)
	mux.HandleFunc("GET /links/{short_code}", linkHandler.GetLink)
	mux.HandleFunc("GET /links", linkHandler.GetLinks)
	mux.HandleFunc("DELETE /links/{short_code}", linkHandler.DeleteLink)
	mux.HandleFunc("GET /links/{short_code}/stats", linkHandler.GetStats)

	// Add middleware
	handlerWrapper := middleware.CorsMiddleware(middleware.LoggingMiddleware(mux))

	server := &http.Server{
		Addr:         ":" + cfg.App.AppPort,
		Handler:      handlerWrapper,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// Channel for server errors
	serverErrors := make(chan error, 1)

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.App.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// Ждём сигнала прибивания или ошибки сервера
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case <-quit:
		log.Println("Received shutdown signal")
	case err := <-serverErrors:
		log.Printf("Server error: %v", err)
	}

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server stopped")
}
