package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/K1la/gc-metrics/internal/collector"
	"github.com/K1la/gc-metrics/internal/handlers"
)

func main() {
	var (
		addr     = flag.String("listen", ":8080", "HTTP listen address")
		interval = flag.Duration("interval", 5*time.Second, "metrics collection interval")
	)
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// запускаем сбор метрик
	collector.Start(ctx, *interval)

	// создаем HTTP сервер
	//srv := handlers.New(*addr)
	srv := handlers.New(*addr)

	// graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("listening on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-done
	log.Println("shutting down...")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
