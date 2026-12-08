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

	var routerClient router.Fetcher
	if cfg.UseSNMP() {
		snmpClient, err := router.NewSNMPClient(router.SNMPConfig{
			Host:         cfg.RouterHost,
			BaseURL:      cfg.RouterURL,
			Port:         cfg.SNMPPort,
			Version:      cfg.SNMPVersion,
			Community:    cfg.SNMPCommunity,
			User:         cfg.SNMPUser,
			AuthProtocol: cfg.SNMPAuthProtocol,
			AuthPassword: cfg.SNMPAuthPassword,
			PrivProtocol: cfg.SNMPPrivProtocol,
			PrivPassword: cfg.SNMPPrivPassword,
		})
		if err != nil {
			log.Fatalf("SNMP 설정 오류: %v", err)
		}
		log.Printf("router mode: SNMP v%s (%s)", snmpClient.Version(), snmpClient.Target())
		routerClient = snmpClient
	} else {
		log.Printf("router mode: HTTP admin RPC (%s)", cfg.RouterURL)
		routerClient = router.NewClient(cfg.RouterURL, cfg.RouterUser, cfg.RouterPassword)
	}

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
