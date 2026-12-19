db:
	docker compose up -d --wait

db-stop:
	docker compose stop

# Remove o banco e o volume: apaga quadros, cards, skills e agentes.
db-reset:
	@printf 'Isto apaga todos os dados do banco. Digite "sim" para continuar: '; \
	read answer; [ "$$answer" = "sim" ] || { echo "nada foi apagado"; exit 1; }
	docker compose down --volumes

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
	go run ./cmd/osamu exec --env-file .env --repo $(repo) --prompt "$(prompt)"

.PHONY: db db-stop db-reset dev generate migration test run-runner

web:
	pnpm dev

.PHONY: web

runner:
	go run ./cmd/osamu runner --foreground --env-file .env

.PHONY: runner

# Cobertura do Go, sem o código gerado pelo sqlc e os ajudantes de teste.
cover:
	@mkdir -p tmp
	go test -count=1 -coverpkg=$$(go list ./internal/... | grep -v -E 'store/db|storetest|e2e' | paste -sd, -) -coverprofile=tmp/cover.out ./...
	@go tool cover -func=tmp/cover.out | tail -1

e2e:
	pnpm test:e2e

# Gera em dist/ os arquivos da CLI que o server entrega (OSAMU_DOWNLOADS_DIR=dist). Precisa do goreleaser.
cli-dist:
	goreleaser release --snapshot --clean --skip=publish

# Tira o osamu desta máquina, para testar a instalação e o `osamu init` do zero.
# Para o runner e apaga o binário. Os dados em ~/.osamu (login, modelo, projetos, worktrees) só
# saem com PURGE=1: `make cli-uninstall PURGE=1`.
OSAMU_BIN ?= $(or $(shell command -v osamu),$(HOME)/.local/bin/osamu)
OSAMU_HOME ?= $(HOME)/.osamu

cli-uninstall:
	-@if [ -x "$(OSAMU_BIN)" ]; then "$(OSAMU_BIN)" runner stop; fi
	@rm -fv "$(OSAMU_BIN)"
ifeq ($(PURGE),1)
	@rm -rf "$(OSAMU_HOME)" && echo "removed $(OSAMU_HOME)"
else
	@echo "kept $(OSAMU_HOME) (login, model, projects): add PURGE=1 to remove it too"
endif

.PHONY: cover e2e cli-dist cli-uninstall
