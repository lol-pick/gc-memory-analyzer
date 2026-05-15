package metrics

import "context"

type Collector interface {
	Collect(ctx context.Context) ([]Metric, error)
}
