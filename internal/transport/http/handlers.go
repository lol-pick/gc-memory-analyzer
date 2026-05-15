package http

import (
	"fmt"
	"log/slog"
	"net/http"

	"gc-memory-analyzer/internal/formatter"
	"gc-memory-analyzer/internal/metrics"
)

type metricsHandler struct {
	logger    *slog.Logger
	collector metrics.Collector
	formatter *formatter.PrometheusFormatter
}

func NewMetricsHandler(
	logger *slog.Logger,
	collector metrics.Collector,
	f *formatter.PrometheusFormatter,
) http.Handler {
	return &metricsHandler{logger: logger, collector: collector, formatter: f}
}

func (h *metricsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ms, err := h.collector.Collect(ctx)
	if err != nil {
		h.logger.Error("ошибка сбора метрик", "err", err, "path", r.URL.Path)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", h.formatter.ContentType())

	if err := h.formatter.Format(w, ms); err != nil {
		h.logger.Error("ошибка форматирования метрик", "err", err)
	}
}

type healthHandler struct{}

func NewHealthHandler() http.Handler { return &healthHandler{} }

func (h *healthHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

type indexHandler struct {
	pprofEnabled bool
}

func NewIndexHandler(pprofEnabled bool) http.Handler {
	return &indexHandler{pprofEnabled: pprofEnabled}
}

func (h *indexHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "gc-memory-analyzer")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Доступные эндпоинты:")
	fmt.Fprintln(w, "  GET /metrics  — метрики runtime/GC в формате Prometheus")
	fmt.Fprintln(w, "  GET /healthz  — liveness-проверка")
	if h.pprofEnabled {
		fmt.Fprintln(w, "  GET /debug/pprof/             — индекс профилировщика")
		fmt.Fprintln(w, "  GET /debug/pprof/heap         — снимок кучи")
		fmt.Fprintln(w, "  GET /debug/pprof/goroutine    — состояние всех горутин")
		fmt.Fprintln(w, "  GET /debug/pprof/profile?seconds=30 — CPU-профиль")
		fmt.Fprintln(w, "  GET /debug/pprof/trace?seconds=5    — трейс рантайма")
	}
}
