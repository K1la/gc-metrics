package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	MemAlloc = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_memory_alloc_bytes",
		Help: "Bytes allocated and still in use.",
	})
	MemTotalAlloc = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_memory_total_alloc_bytes",
		Help: "Total bytes allocated (even if freed).",
	})
	MemSys = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_memory_sys_bytes",
		Help: "Total bytes obtained from system.",
	})
	MemMallocs = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_memory_mallocs_total",
		Help: "Total number of mallocs.",
	})
	MemFrees = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_memory_frees_total",
		Help: "Total number of frees.",
	})
	NumGC = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_gc_cycles_total",
		Help: "Number of completed GC cycles.",
	})
	LastGCTime = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_gc_last_gc_time_seconds",
		Help: "Time of last GC (Unix seconds).",
	})
	PauseTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_gc_pause_total_seconds",
		Help: "Total GC pause time in seconds.",
	})
	GCPercent = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_gc_percent_setting",
		Help: "Current GC percent setting (GOGC).",
	})
)

func Register() {
	prometheus.MustRegister(
		MemAlloc, MemTotalAlloc, MemSys,
		MemMallocs, MemFrees,
		NumGC, LastGCTime, PauseTotal, GCPercent,
	)
}
