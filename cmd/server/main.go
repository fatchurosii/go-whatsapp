package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"wa-gateway/internal/config"
	"wa-gateway/internal/handler"
	"wa-gateway/internal/service"
	"wa-gateway/pkg/whatsapp"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[FATAL] Failed to load configuration: %v", err)
	}

	log.Println("[INFO] Starting WhatsApp Gateway - Multi Device")
	log.Printf("[INFO] Port: %s", cfg.Port)

	// Initialize WhatsApp manager
	waManager := whatsapp.NewManager()

	// Initialize service layer
	waService := service.NewWhatsAppService(waManager)

	// Initialize handler layer
	waHandler := handler.NewWhatsAppHandler(waService)

	// Setup router
	router := handler.NewRouter(waHandler, cfg.APIToken)
	httpHandler := router.SetupRoutes()

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      httpHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("[SERVER] Running on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down server...")

	// Disconnect all WhatsApp devices
	log.Println("[INFO] Disconnecting all WhatsApp devices...")
	waService.DisconnectAllDevices()

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] Server forced to shutdown: %v", err)
	}

	log.Println("[INFO] Server stopped gracefully")
}
