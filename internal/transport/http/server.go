package http

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/pprof"

	"gc-memory-analyzer/internal/config"
	"gc-memory-analyzer/internal/formatter"
	"gc-memory-analyzer/internal/metrics"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

func NewServer(
	cfg config.Config,
	logger *slog.Logger,
	collector metrics.Collector,
	prometheusFormatter *formatter.PrometheusFormatter,
) *Server {
	mux := http.NewServeMux()

	mux.Handle("/metrics", NewMetricsHandler(logger, collector, prometheusFormatter))

	mux.Handle("/healthz", NewHealthHandler())

	mux.Handle("/", NewIndexHandler(cfg.EnablePprof))

	if cfg.EnablePprof {
		registerPprof(mux)
	}

	httpServer := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      mux,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	return &Server{httpServer: httpServer, logger: logger}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func registerPprof(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}
