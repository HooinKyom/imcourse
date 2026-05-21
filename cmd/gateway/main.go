package main

import (
	"log/slog"
	"net/http"

	"im-course-lab/internal/auth"
	"im-course-lab/internal/config"
	"im-course-lab/internal/httpapi"
	"im-course-lab/internal/observability"
	"im-course-lab/internal/realtime"
	syncsvc "im-course-lab/internal/sync"
)

func main() {
	cfg := config.Load()
	logger := observability.NewLogger("local")

	hub := realtime.NewHub()
	tokens := auth.NewTokenService(cfg.JWTSecret)
	server := httpapi.NewServer(tokens, nil, syncsvc.NewService(nil), hub)

	logger.Info("gateway listening", slog.String("addr", cfg.Addr))
	if err := http.ListenAndServe(cfg.Addr, server.Routes()); err != nil {
		logger.Error("gateway stopped", slog.Any("error", err))
	}
}
