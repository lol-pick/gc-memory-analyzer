package metrics

import "context"

// Collector — это "порт" в терминах Clean Architecture / Hexagonal architecture.
//
// HTTP-слой работает только с этим интерфейсом и НЕ знает, откуда берутся метрики.
// Благодаря этому:
//
//   - можно подменить реализацию в тестах (например, FakeCollector со
//     заранее заданными значениями);
//   - можно завести второй коллектор (например, для метрик из БД) и комбинировать
//     их через MultiCollector — domain не придётся менять.
//
// Метод принимает context.Context, чтобы можно было прервать сбор, если клиент
// закрыл соединение или истёк таймаут.
type Collector interface {
	Collect(ctx context.Context) ([]Metric, error)
}
