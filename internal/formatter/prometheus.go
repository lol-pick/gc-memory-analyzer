// Package formatter отвечает за сериализацию доменных метрик в конкретный wire-формат.
//
// Это "адаптер" во внешнем кольце Clean Architecture: он зависит от metrics.Metric,
// но metrics — не зависит от него. Если завтра нам понадобится OpenMetrics, JSON
// или OpenTelemetry — добавим новый формат рядом, не трогая domain.
package formatter

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"gc-memory-analyzer/internal/metrics"
)

// PrometheusFormatter сериализует метрики в Prometheus text exposition format v0.0.4.
//
// Спецификация: https://prometheus.io/docs/instrumenting/exposition_formats/
//
// Структура не имеет состояния, но мы оставляем тип и конструктор для единообразия
// и чтобы в будущем можно было добавить опции (например, кастомные time labels).
type PrometheusFormatter struct{}

// NewPrometheusFormatter возвращает новый форматтер.
func NewPrometheusFormatter() *PrometheusFormatter {
	return &PrometheusFormatter{}
}

// ContentType возвращает MIME-тип, который ожидает Prometheus при scrape.
// Это значение нужно проставить в HTTP-заголовок Content-Type ответа.
func (f *PrometheusFormatter) ContentType() string {
	return "text/plain; version=0.0.4; charset=utf-8"
}

// Format пишет все метрики в w в формате:
//
//	# HELP <name> <help text>
//	# TYPE <name> <counter|gauge>
//	<name>{label="value",...} <float value>
//
// Метрики сортируются по имени — это делает вывод детерминированным,
// что важно для тестов и для diff'ов между скрейпами.
func (f *PrometheusFormatter) Format(w io.Writer, ms []metrics.Metric) error {
	// Не мутируем входной срез — копируем, чтобы вызывающий код не получил неожиданных эффектов.
	sorted := make([]metrics.Metric, len(ms))
	copy(sorted, ms)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })

	for _, m := range sorted {
		if _, err := fmt.Fprintf(w, "# HELP %s %s\n", m.Name, escapeHelp(m.Help)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "# TYPE %s %s\n", m.Name, m.Type); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s%s %s\n", m.Name, renderLabels(m.Labels), formatFloat(m.Value)); err != nil {
			return err
		}
	}
	return nil
}

// escapeHelp экранирует символы, которые ломают строку HELP по спецификации.
func escapeHelp(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	return s
}

// escapeLabelValue экранирует обратные слэши, переводы строк и кавычки в значении лейбла.
func escapeLabelValue(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// renderLabels превращает map в каноничный вид {k1="v1",k2="v2"}.
// Ключи сортируются — снова ради детерминизма вывода.
func renderLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString("{")
	for i, k := range keys {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `%s="%s"`, k, escapeLabelValue(labels[k]))
	}
	b.WriteString("}")
	return b.String()
}

// formatFloat выводит число в виде, который понимает Prometheus.
// fmt.Sprintf("%g", ...) корректно обрабатывает NaN, +Inf, -Inf и обычные числа,
// убирая хвостовые нули.
func formatFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}
