package metrics

type MetricType string

const (
	TypeCounter MetricType = "counter"
	TypeGauge   MetricType = "gauge"
)

type Metric struct {
	Name string

	Help string

	Type MetricType

	Value float64

	Labels map[string]string
}
