package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/badugisoft/iptime-fw-checker/internal/cache"
	"github.com/badugisoft/iptime-fw-checker/internal/config"
	"github.com/badugisoft/iptime-fw-checker/internal/router"
	"github.com/badugisoft/iptime-fw-checker/internal/scraper"
	"github.com/badugisoft/iptime-fw-checker/internal/server"
)

func main() {
	cfg := config.Load(".env")

	cacheStore := cache.NewStore(cfg.CachePath)
	routerClient := router.NewClient(cfg.RouterURL, cfg.RouterUser, cfg.RouterPassword)
	releaseScraper := scraper.NewScraper()

	handler := server.New(cacheStore, routerClient, releaseScraper)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("ipTIME Firmware Checker listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
