package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/trobukan/alice/internal/dailymessages"
	"github.com/trobukan/alice/internal/server"
)

func Run() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	rawSource := os.Getenv("DAILY_MESSAGES_CSV_URL")
	if rawSource == "" {
		slog.Warn("DAILY_MESSAGES_CSV_URL is not set; daily messages will be empty")
	}
	daily := dailymessages.New(rawSource, dailymessages.DefaultTTL)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           server.New(daily),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown", "error", err)
		}
	}()

	slog.Info("rodando en el puerto", "port", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
