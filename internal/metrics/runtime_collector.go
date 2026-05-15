package metrics

import (
	"context"
	"runtime"
	"runtime/debug"
)

type RuntimeCollector struct {
	namespace string
}

func NewRuntimeCollector(namespace string) *RuntimeCollector {
	return &RuntimeCollector{namespace: namespace}
}

func (c *RuntimeCollector) Collect(ctx context.Context) ([]Metric, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	numGoroutine := float64(runtime.NumGoroutine())

	prefix := c.namespace + "_go_"

	return []Metric{
		// === Память: общая картина ===
		{
			Name:  prefix + "memstats_alloc_bytes",
			Help:  "Количество байт, выделенных в куче и ещё не освобождённых (живые объекты).",
			Type:  TypeGauge,
			Value: float64(ms.Alloc),
		},
		{
			Name:  prefix + "memstats_alloc_bytes_total",
			Help:  "Совокупный размер выделенной памяти в куче за всё время работы процесса.",
			Type:  TypeCounter,
			Value: float64(ms.TotalAlloc),
		},
		{
			Name:  prefix + "memstats_sys_bytes",
			Help:  "Всего байт виртуальной памяти, запрошенной у ОС процессом.",
			Type:  TypeGauge,
			Value: float64(ms.Sys),
		},

		// === Куча ===
		{
			Name:  prefix + "memstats_heap_alloc_bytes",
			Help:  "Байт, занятых живыми объектами в куче (то же, что Alloc, но явно про heap).",
			Type:  TypeGauge,
			Value: float64(ms.HeapAlloc),
		},
		{
			Name:  prefix + "memstats_heap_sys_bytes",
			Help:  "Байт памяти кучи, полученных у ОС (включая зарезервированную, но неиспользуемую).",
			Type:  TypeGauge,
			Value: float64(ms.HeapSys),
		},
		{
			Name:  prefix + "memstats_heap_idle_bytes",
			Help:  "Байт в незанятых (idle) span'ах кучи — потенциально могут быть возвращены ОС.",
			Type:  TypeGauge,
			Value: float64(ms.HeapIdle),
		},
		{
			Name:  prefix + "memstats_heap_inuse_bytes",
			Help:  "Байт в используемых span'ах кучи.",
			Type:  TypeGauge,
			Value: float64(ms.HeapInuse),
		},
		{
			Name:  prefix + "memstats_heap_released_bytes",
			Help:  "Байт физической памяти, возвращённых ОС (madvise/MEM_DECOMMIT).",
			Type:  TypeGauge,
			Value: float64(ms.HeapReleased),
		},
		{
			Name:  prefix + "memstats_heap_objects",
			Help:  "Текущее количество живых объектов в куче.",
			Type:  TypeGauge,
			Value: float64(ms.HeapObjects),
		},

		// === Стек и внутренние структуры рантайма ===
		{
			Name:  prefix + "memstats_stack_inuse_bytes",
			Help:  "Байт в используемых стек-span'ах горутин.",
			Type:  TypeGauge,
			Value: float64(ms.StackInuse),
		},
		{
			Name:  prefix + "memstats_stack_sys_bytes",
			Help:  "Байт стеков, полученных от ОС.",
			Type:  TypeGauge,
			Value: float64(ms.StackSys),
		},
		{
			Name:  prefix + "memstats_mspan_inuse_bytes",
			Help:  "Байт в используемых структурах mspan (метаданные кучи).",
			Type:  TypeGauge,
			Value: float64(ms.MSpanInuse),
		},
		{
			Name:  prefix + "memstats_mspan_sys_bytes",
			Help:  "Байт памяти под mspan, полученных от ОС.",
			Type:  TypeGauge,
			Value: float64(ms.MSpanSys),
		},
		{
			Name:  prefix + "memstats_mcache_inuse_bytes",
			Help:  "Байт в используемых структурах mcache (per-P кеши аллокатора).",
			Type:  TypeGauge,
			Value: float64(ms.MCacheInuse),
		},
		{
			Name:  prefix + "memstats_mcache_sys_bytes",
			Help:  "Байт памяти под mcache от ОС.",
			Type:  TypeGauge,
			Value: float64(ms.MCacheSys),
		},
		{
			Name:  prefix + "memstats_buck_hash_sys_bytes",
			Help:  "Байт памяти под bucket-хеши встроенного профилировщика.",
			Type:  TypeGauge,
			Value: float64(ms.BuckHashSys),
		},
		{
			Name:  prefix + "memstats_gc_sys_bytes",
			Help:  "Байт памяти, занятой метаданными GC (bitmap, write-barrier и т.д.).",
			Type:  TypeGauge,
			Value: float64(ms.GCSys),
		},
		{
			Name:  prefix + "memstats_other_sys_bytes",
			Help:  "Прочая системная память рантайма.",
			Type:  TypeGauge,
			Value: float64(ms.OtherSys),
		},

		// === Аллокации (счётчики) ===
		{
			Name:  prefix + "memstats_mallocs_total",
			Help:  "Совокупное число выделений объектов в куче.",
			Type:  TypeCounter,
			Value: float64(ms.Mallocs),
		},
		{
			Name:  prefix + "memstats_frees_total",
			Help:  "Совокупное число освобождений объектов в куче.",
			Type:  TypeCounter,
			Value: float64(ms.Frees),
		},
		{
			Name:  prefix + "memstats_lookups_total",
			Help:  "Совокупное число операций поиска указателя (служебная статистика).",
			Type:  TypeCounter,
			Value: float64(ms.Lookups),
		},

		// === Сборка мусора ===
		{
			Name:  prefix + "memstats_next_gc_bytes",
			Help:  "Целевой размер кучи, при достижении которого запустится следующий цикл GC.",
			Type:  TypeGauge,
			Value: float64(ms.NextGC),
		},
		{
			Name:  prefix + "memstats_last_gc_time_seconds",
			Help:  "Момент завершения последнего GC в Unix-секундах (с микросекундами).",
			Type:  TypeGauge,
			Value: float64(ms.LastGC) / 1e9,
		},
		{
			Name:  prefix + "memstats_gc_pause_total_seconds",
			Help:  "Суммарное время stop-the-world пауз GC за всё время работы, секунды.",
			Type:  TypeCounter,
			Value: float64(ms.PauseTotalNs) / 1e9,
		},
		{
			Name:  prefix + "memstats_num_gc_total",
			Help:  "Совокупное число завершённых циклов GC.",
			Type:  TypeCounter,
			Value: float64(ms.NumGC),
		},
		{
			Name:  prefix + "memstats_num_forced_gc_total",
			Help:  "Сколько раз GC был запущен принудительно вызовом runtime.GC().",
			Type:  TypeCounter,
			Value: float64(ms.NumForcedGC),
		},
		{
			Name:  prefix + "memstats_gc_cpu_fraction",
			Help:  "Доля CPU, потраченная на GC с момента старта процесса (0..1).",
			Type:  TypeGauge,
			Value: ms.GCCPUFraction,
		},

		// === Прочее, что часто оказывается полезным ===
		{
			Name:  prefix + "goroutines",
			Help:  "Текущее количество горутин (живых).",
			Type:  TypeGauge,
			Value: numGoroutine,
		},
		{
			Name:  prefix + "gc_percent",
			Help:  "Текущее значение GOGC (debug.SetGCPercent). -1 = GC выключен.",
			Type:  TypeGauge,
			Value: float64(currentGCPercent()),
		},
	}, nil
}

func currentGCPercent() int {
	prev := debug.SetGCPercent(100)
	debug.SetGCPercent(prev)
	return prev
}
