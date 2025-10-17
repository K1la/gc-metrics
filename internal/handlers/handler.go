package handlers

import (
	"fmt"
	"net/http"
	_ "net/http/pprof" // автоматически добавляет /debug/pprof
	"runtime/debug"
	"strconv"

	"github.com/K1la/gc-metrics/internal/metrics"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func New(addr string) *http.Server {
	mux := http.NewServeMux()

	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/gc", gcHandler)
	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/debug/pprof/", http.DefaultServeMux.ServeHTTP)

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}

func rootHandler(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintf(w, "mem-gc-exporter\n"+
		"Endpoints:\n"+
		"  /metrics - Prometheus metrics\n"+
		"  /debug/pprof/ - Go pprof\n"+
		"  /gc?percent=N - change GC percent (e.g. 100, -1)\n")
}

func gcHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		p := r.URL.Query().Get("percent")
		if p == "" {
			http.Error(w, "missing 'percent' parameter", http.StatusBadRequest)
			return
		}
		val, err := strconv.Atoi(p)
		if err != nil {
			http.Error(w, "invalid value", http.StatusBadRequest)
			return
		}
		prev := debug.SetGCPercent(val)
		metrics.GCPercent.Set(float64(val))
		fmt.Fprintf(w, "GOGC changed: previous=%d new=%d\n", prev, val)
	default:
		fmt.Fprintf(w, "Use POST /gc?percent=N to set GOGC.\n")
	}
}
