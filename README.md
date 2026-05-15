# gc-memory-analyzer

Маленький Go-сервис, который через HTTP отдаёт метрики памяти и сборщика мусора в формате **Prometheus exposition format**, а также эндпоинты `net/http/pprof` для глубокой диагностики.

Сделано «по-взрослому»:

- чистая архитектура (domain / formatter / transport — независимые слои);
- никакого хардкода: всё через переменные окружения;
- graceful shutdown по SIGINT/SIGTERM;
- структурированный лог (`log/slog`);
- ноль внешних зависимостей — только стандартная библиотека.

## Структура проекта

```
gc-memory-analyzer/
├── cmd/server/main.go                       # composition root: связывает все слои
├── internal/
│   ├── config/config.go                     # загрузка настроек из env
│   ├── metrics/
│   │   ├── metric.go                        # доменная модель (Metric, MetricType)
│   │   ├── collector.go                     # интерфейс Collector (port)
│   │   └── runtime_collector.go             # реализация: ReadMemStats + GCStats
│   ├── formatter/prometheus.go              # сериализация в text exposition format
│   └── transport/http/
│       ├── server.go                        # http.Server + маршруты + pprof
│       └── handlers.go                      # /metrics, /healthz, индекс
├── examples/requests.http                   # примеры curl-запросов
├── Makefile                                 # удобные команды
├── go.mod
└── README.md
```

Зависимости направлены строго в одну сторону: `transport → formatter → metrics`. Доменный слой (`metrics`) ничего «снаружи» не импортирует, поэтому его легко тестировать и переиспользовать.

## Требования

- Go 1.22+

## Запуск

```bash
# из корня репозитория
go run ./cmd/server
```

В логах увидите что-то вроде:

```json
{"time":"...","level":"INFO","msg":"HTTP-сервер запущен","addr":":8080"}
```

## Переменные окружения

| Переменная           | По умолчанию | Что делает                                                                     |
|----------------------|--------------|--------------------------------------------------------------------------------|
| `HTTP_ADDR`          | `:8080`      | Адрес HTTP-сервера                                                             |
| `METRICS_NAMESPACE`  | `gcmem`      | Префикс метрик (в Prometheus: `gcmem_go_memstats_alloc_bytes`)                 |
| `GC_PERCENT`         | `100`        | Значение `debug.SetGCPercent`. Меньше → GC чаще. `-1` отключает GC             |
| `ENABLE_PPROF`       | `true`       | Регистрировать ли эндпоинты `/debug/pprof/*`                                   |
| `READ_TIMEOUT`       | `5s`         | Read timeout HTTP-сервера                                                      |
| `WRITE_TIMEOUT`      | `10s`        | Write timeout HTTP-сервера                                                     |
| `SHUTDOWN_TIMEOUT`   | `10s`        | Сколько ждать активных запросов при остановке                                  |

Пример с кастомным GC:

```bash
HTTP_ADDR=":9100" METRICS_NAMESPACE="payments" GC_PERCENT=50 \
    go run ./cmd/server
```

## Эндпоинты

| Метод | Путь                          | Назначение                                              |
|-------|-------------------------------|---------------------------------------------------------|
| GET   | `/`                           | Текстовая «карта» эндпоинтов                            |
| GET   | `/metrics`                    | Метрики runtime/GC в формате Prometheus                 |
| GET   | `/healthz`                    | Liveness-проверка (всегда 200 OK)                       |
| GET   | `/debug/pprof/`               | Индекс профилировщика                                   |
| GET   | `/debug/pprof/heap`           | Снимок кучи                                             |
| GET   | `/debug/pprof/goroutine`      | Состояние всех горутин                                  |
| GET   | `/debug/pprof/profile?seconds=30` | CPU-профиль                                         |
| GET   | `/debug/pprof/trace?seconds=5`    | Трейс рантайма                                      |

## Примеры запросов

```bash
# Все метрики
curl -s http://localhost:8080/metrics

# Только то, что касается GC
curl -s http://localhost:8080/metrics | grep -E 'num_gc|gc_pause|gc_cpu'

# Только аллокации
curl -s http://localhost:8080/metrics | grep -E 'mallocs|frees|alloc'

# Health
curl -i http://localhost:8080/healthz
```

### Профилирование

```bash
# Снимок кучи и анализ в pprof
curl -s -o heap.out http://localhost:8080/debug/pprof/heap
go tool pprof heap.out
# (pprof) top
# (pprof) web

# CPU-профиль за 30 секунд
go tool pprof "http://localhost:8080/debug/pprof/profile?seconds=30"

# Трейс рантайма (gc, шедулинг, syscalls)
curl -s -o trace.out "http://localhost:8080/debug/pprof/trace?seconds=5"
go tool trace trace.out
```

## Какие метрики отдаются

Все метрики имеют префикс `${METRICS_NAMESPACE}_go_`. Краткий список (полный — в `internal/metrics/runtime_collector.go`):

- **Память**: `memstats_alloc_bytes`, `memstats_alloc_bytes_total`, `memstats_sys_bytes`, `memstats_heap_*`, `memstats_stack_*`
- **Аллокации**: `memstats_mallocs_total`, `memstats_frees_total`
- **GC**: `memstats_num_gc_total`, `memstats_gc_pause_total_seconds`, `memstats_last_gc_time_seconds`, `memstats_next_gc_bytes`, `memstats_gc_cpu_fraction`
- **Прочее**: `goroutines`, `gc_percent`

## Конфигурация Prometheus scrape

```yaml
scrape_configs:
  - job_name: 'gc-memory-analyzer'
    scrape_interval: 15s
    static_configs:
      - targets: ['localhost:8080']
```

## Как это работает (двумя абзацами)

При каждом GET `/metrics` обработчик вызывает `RuntimeCollector.Collect(ctx)`. Тот делает `runtime.ReadMemStats(&ms)` (это краткий stop-the-world — порядок микросекунд), плюс `debug.ReadGCStats(&gc)`, и упаковывает выбранные поля в нейтральный список `[]metrics.Metric` (имя/help/тип/значение). После этого `PrometheusFormatter.Format(w, ms)` пишет их в ответ в text exposition format с сортировкой по имени.

Параметр `GC_PERCENT` применяется ровно один раз при старте через `debug.SetGCPercent`. Это и есть та самая «настройка рантайма», о которой просит задание: 100 — дефолт Go, 50 — гонять GC чаще (нужнее CPU, меньше пиковая память), 200 — наоборот. Эндпоинты `pprof` подключены к нашему `*http.ServeMux` явно (без побочного импорта), чтобы не цеплять `http.DefaultServeMux` и иметь возможность выключить их флагом.
