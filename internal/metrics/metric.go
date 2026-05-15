// Package metrics — это доменный слой (entities + use cases в терминах Clean Architecture).
//
// Здесь живут:
//   - Metric — доменный объект, описывающий одну метрику в нейтральном виде
//     (без привязки к Prometheus, OpenTelemetry или к runtime).
//   - Collector — интерфейс (порт), через который HTTP-слой получает метрики.
//   - RuntimeCollector — конкретная реализация, которая собирает данные из runtime/debug.
//
// Доменный слой не импортирует ничего из transport, formatter или config —
// зависимости идут только в одну сторону: внешние слои → доменный.
package metrics

// MetricType описывает тип метрики в соответствии с моделью Prometheus.
//
// Counter — монотонно растущая величина (сбрасывается только при перезапуске).
// Gauge   — мгновенное значение, может расти и падать.
//
// Мы намеренно не используем строки прямо в коллекторе, чтобы при опечатке
// получить ошибку компиляции, а не битый вывод.
type MetricType string

const (
	TypeCounter MetricType = "counter"
	TypeGauge   MetricType = "gauge"
)

// Metric — доменный объект, описывающий одну точку измерения.
//
// Этот тип не знает ни про HTTP, ни про формат Prometheus, ни про runtime.
// Любой источник метрик может произвести Metric, и любой формат (Prometheus,
// JSON, OpenMetrics) может его сериализовать.
type Metric struct {
	// Name — полное имя метрики, уже с namespace (например, "gcmem_go_memstats_alloc_bytes").
	Name string

	// Help — человекочитаемое описание, попадёт в комментарий "# HELP" в Prometheus exposition format.
	Help string

	// Type — Counter или Gauge.
	Type MetricType

	// Value — текущее значение. Для Counter имеется в виду накопленное значение с момента старта.
	Value float64

	// Labels — необязательные ярлыки (метки). Например {"phase":"sweep"}.
	// Если меток нет, можно оставить nil.
	Labels map[string]string
}
