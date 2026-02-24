package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"

	"dasm-honeypot/internal/logger"
	"dasm-honeypot/internal/server"
	"dasm-honeypot/pkg/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	log := logger.Init(cfg.LogLevel)
	defer logger.Close()

	log.WithFields(logrus.Fields{
		"version": cfg.Version,
		"port":    cfg.Port,
	}).Info("starting dasm-honeypot")

	// Create server
	srv := server.New(log, cfg)

	// HTTP server
	httpServer := &http.Server{
		Addr:         cfg.Port,
		Handler:      srv,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.WithField("addr", cfg.Port).Info("honeypot server listening")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("server error")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.WithError(err).Error("server forced to shutdown")
	}

	log.Info("server exited")
}
