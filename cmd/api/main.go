package main

import (
	"context"
	"log"
	"net/http"

	"im-course-lab/internal/auth"
	"im-course-lab/internal/chat"
	"im-course-lab/internal/config"
	"im-course-lab/internal/db"
	"im-course-lab/internal/httpapi"
	"im-course-lab/internal/realtime"
	syncsvc "im-course-lab/internal/sync"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer pool.Close()

	repo := chat.NewSQLRepository(pool)
	hub := realtime.NewHub()
	syncService := syncsvc.NewService(repo)
	tokens := auth.NewTokenService(cfg.JWTSecret)
	server := httpapi.NewServer(tokens, repo, syncService, hub)

	log.Printf("api listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, server.Routes()); err != nil {
		log.Fatal(err)
	}
}
