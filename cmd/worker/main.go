package main

import (
	"context"
	"log/slog"

	"im-course-lab/internal/config"
	"im-course-lab/internal/delivery"
	"im-course-lab/internal/observability"
	"im-course-lab/internal/postgres"
	"im-course-lab/internal/realtime"
)

func main() {
	_ = config.Load()
	logger := observability.NewLogger("local")
	worker := delivery.NewWorker(postgres.NewOutboxStore(), realtime.NewHub())
	if err := worker.RunOnce(context.Background()); err != nil {
		logger.Info("worker exercise not implemented yet", slog.Any("error", err))
	}
}
