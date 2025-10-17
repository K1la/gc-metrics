package collector

import (
	"context"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/K1la/gc-metrics/internal/metrics"
)

func Start(ctx context.Context, interval time.Duration) {
	metrics.Register()

	// инициализируем GC percent
	debug.SetGCPercent(100)
	metrics.GCPercent.Set(100)

	var prevMallocs, prevFrees, prevPause uint64
	var prevGC uint32

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				var m runtime.MemStats
				runtime.ReadMemStats(&m)

				metrics.MemAlloc.Set(float64(m.Alloc))
				metrics.MemTotalAlloc.Set(float64(m.TotalAlloc))
				metrics.MemSys.Set(float64(m.Sys))

				if m.Mallocs >= prevMallocs {
					metrics.MemMallocs.Add(float64(m.Mallocs - prevMallocs))
				}
				if m.Frees >= prevFrees {
					metrics.MemFrees.Add(float64(m.Frees - prevFrees))
				}
				if m.NumGC >= prevGC {
					metrics.NumGC.Add(float64(m.NumGC - prevGC))
				}
				if m.PauseTotalNs >= prevPause {
					metrics.PauseTotal.Add(float64(m.PauseTotalNs-prevPause) / 1e9)
				}

				if m.LastGC > 0 {
					metrics.LastGCTime.Set(float64(m.LastGC) / 1e9)
				}

				prevMallocs, prevFrees, prevGC, prevPause = m.Mallocs, m.Frees, m.NumGC, m.PauseTotalNs
			}
		}
	}()
}
