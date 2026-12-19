.PHONY: up down logs api frontend test

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

api:
	cd backend && go run ./cmd/api

frontend:
	cd frontend && npm run dev

test:
	cd backend && go test ./...
