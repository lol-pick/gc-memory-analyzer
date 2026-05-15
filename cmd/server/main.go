package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"gc-memory-analyzer/internal/config"
	"gc-memory-analyzer/internal/formatter"
	"gc-memory-analyzer/internal/metrics"
	httpTransport "gc-memory-analyzer/internal/transport/http"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 2. Конфигурация.
	cfg, err := config.Load()
	if err != nil {
		logger.Error("ошибка загрузки конфигурации", "err", err)
		os.Exit(1)
	}
	logger.Info("конфигурация загружена",
		"addr", cfg.HTTPAddr,
		"namespace", cfg.MetricsNamespace,
		"gc_percent", cfg.GCPercent,
		"pprof", cfg.EnablePprof,
	)

	prevGCPercent := debug.SetGCPercent(cfg.GCPercent)
	logger.Info("установлен GC percent", "new", cfg.GCPercent, "prev", prevGCPercent)

	collector := metrics.NewRuntimeCollector(cfg.MetricsNamespace)
	prometheusFormatter := formatter.NewPrometheusFormatter()

	server := httpTransport.NewServer(cfg, logger, collector, prometheusFormatter)

	serverErrCh := make(chan error, 1)
	go func() {
		logger.Info("HTTP-сервер запущен", "addr", cfg.HTTPAddr)
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		logger.Info("получен сигнал, выполняю graceful shutdown", "signal", sig.String())
	case err := <-serverErrCh:
		if err != nil {
			logger.Error("ошибка HTTP-сервера", "err", err)
			os.Exit(1)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("ошибка при остановке сервера", "err", err)
		os.Exit(1)
	}
	logger.Info("сервер остановлен корректно")
}
