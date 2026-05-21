.PHONY: test test-httpapi test-auth test-sync test-realtime test-chat run-api run-gateway run-worker web proto

test:
	go test ./...

test-httpapi:
	go test ./internal/httpapi

test-auth:
	go test ./internal/auth

test-sync:
	go test ./internal/sync

test-realtime:
	go test ./internal/realtime

test-chat:
	go test ./internal/chat

run-api:
	go run ./cmd/api

run-gateway:
	go run ./cmd/gateway

run-worker:
	go run ./cmd/worker

web:
	cd web && npm run dev

proto:
	powershell -ExecutionPolicy Bypass -File .\scripts\generate-proto.ps1
