package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"resilient-scatter-gather/internal/adapter/mock"
	"resilient-scatter-gather/internal/gateway"
	"resilient-scatter-gather/internal/transport/http/handler"
)

const (
	sla             = 200 * time.Millisecond
	shutdownTimeout = 5 * time.Second
)

func main() {
	agg := gateway.NewAggregator(
		mock.UserService{},
		mock.PermissionsService{},
		mock.VectorMemory{},
		sla,
	)

	h := handler.NewSummaryHandler(agg)

	mux := http.NewServeMux()
	mux.HandleFunc("/chat/summary", h.GetChatSummary)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-sigCtx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}

	log.Println("server gracefully stopped")
}
