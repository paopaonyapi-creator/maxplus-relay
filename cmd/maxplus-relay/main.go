package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maxplus/relay/internal/config"
	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/events"
	"github.com/maxplus/relay/internal/health"
	"github.com/maxplus/relay/internal/logging"
	"github.com/maxplus/relay/internal/middleware"
	"github.com/maxplus/relay/internal/proxy"
	"github.com/maxplus/relay/internal/reload"
	"github.com/maxplus/relay/internal/router"
	"github.com/maxplus/relay/internal/webui"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	listenOverride := flag.String("listen", "", "override listen address")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\033[31mERROR\033[0m config: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nPress Enter to exit...")
		fmt.Scanln()
		os.Exit(1)
	}

	if *listenOverride != "" {
		cfg.Server.Listen = *listenOverride
	}

	logger := logging.New(cfg.Logging)
	pool := endpoint.NewPool(cfg.Endpoints, cfg.CircuitBreaker)
	rtr := router.New(cfg, pool)
	bus := events.NewBus(1000)

	handler := proxy.NewHandler(rtr, pool, cfg, logger, bus)
	metrics := &middleware.Metrics{}

	var checker *health.Checker
	if cfg.HealthCheck.Enabled {
		checker = health.NewChecker(pool, cfg.HealthCheck.Interval, cfg.HealthCheck.Timeout, logger)
	}

	mux := http.NewServeMux()
	ui := webui.NewHandler(bus, pool, cfg.Server.Username, cfg.Server.Password)
	ui.Register(mux)

	var h http.Handler = handler
	h = metrics.Middleware(h)
	h = middleware.RequestID(h)
	h = middleware.Recovery(h)
	if cfg.Server.Username != "" || cfg.Server.Password != "" {
		h = middleware.BasicAuth(h, cfg.Server.Username, cfg.Server.Password)
	}
	mux.Handle("/", h)

	logger.Banner(cfg.Server.Listen, pool.Count(), pool.HealthyCount(),
		rtr.GroupCount(), rtr.AliasCount())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if checker != nil {
		go checker.Start(ctx)
	}

	// config hot-reload
	watcher := reload.NewWatcher(*configPath, 5*time.Second, func(newCfg *config.Config) error {
		newPool := endpoint.NewPool(newCfg.Endpoints, newCfg.CircuitBreaker)
		newRouter := router.New(newCfg, newPool)
		handler.Reload(newRouter, newPool, newCfg)
		logger.Reload(newCfg.Logging)
		if checker != nil {
			checker.SetPool(newPool)
		}
		ui.SetPool(newPool)
		logger.Info("reload OK: %d endpoints, %d groups, %d aliases",
			newPool.Count(), newRouter.GroupCount(), newRouter.AliasCount())
		logger.HealthTable(newPool.All())
		return nil
	}, logger)
	go watcher.Start(ctx)

	logger.HealthTable(pool.All())
	logger.Info("dashboard: http://%s/ui", cfg.Server.Listen)

	srv := &http.Server{
		Addr:         cfg.Server.Listen,
		Handler:      mux,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		logger.Info("server starting on %s", cfg.Server.Listen)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error: %v", err)
			fmt.Fprintf(os.Stderr, "\nPress Enter to exit...")
			fmt.Scanln()
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh

	logger.Warn("received %v, shutting down...", sig)
	logger.Info("metrics: %s", metrics.Summary())

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.GracefulShutdown)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error: %v", err)
	}

	logger.Info("goodbye")
}
