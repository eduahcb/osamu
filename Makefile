db:
	docker compose up -d --wait

db-stop:
	docker compose stop

dev: db
	go tool -modfile=tools.mod air

generate:
	go tool -modfile=tools.mod sqlc generate

migration:
	@test -n "$(name)" || (echo "uso: make migration name=algo" && exit 1)
	go tool -modfile=tools.mod goose -s -dir internal/server/store/migrations create $(name) sql

test:
	go test ./...

run-runner:
	go run ./cmd/runner --repo $(repo) --prompt "$(prompt)"

.PHONY: db db-stop dev generate migration test run-runner

web:
	pnpm dev

.PHONY: web

runner:
	go run ./cmd/runner --connect

.PHONY: runner
