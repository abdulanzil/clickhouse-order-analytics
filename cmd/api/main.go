package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdulanzil/clickhouse-order-analytics/internal/analytics"
	"github.com/abdulanzil/clickhouse-order-analytics/internal/clickhouse"
	"github.com/abdulanzil/clickhouse-order-analytics/internal/config"
)

func main() {
	cfg := config.Load()

	conn, err := clickhouse.Connect(cfg)
	if err != nil {
		log.Fatalf("connect to clickhouse: %v", err)
	}
	defer conn.Close()

	handler := analytics.NewHandler(analytics.NewRepository(conn))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /events", handler.IngestEvents)
	mux.HandleFunc("GET /analytics/revenue", handler.GetRevenue)

	server := &http.Server{Addr: ":" + cfg.APIPort, Handler: mux}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("analytics API listening on port %s", cfg.APIPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
