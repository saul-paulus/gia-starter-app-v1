MIGRATE_BIN=$(HOME)/go/bin/sql-migrate
# sql-migrate reads ${DB_*} from the shell environment; load .env so `make migrate-*` works after `cp .env.example .env`.
LOAD_ENV = if [ -f .env ]; then set -a; . ./.env; set +a; fi;

.PHONY: migrate-up migrate-down migrate-new migrate-status

migrate-up:
	@$(LOAD_ENV) $(MIGRATE_BIN) up -config=dbconfig.yml -env=development

migrate-down:
	@$(LOAD_ENV) $(MIGRATE_BIN) down -config=dbconfig.yml -env=development

migrate-new:
	@$(LOAD_ENV) $(MIGRATE_BIN) new -config=dbconfig.yml -env=development $(name)

migrate-status:
	@$(LOAD_ENV) $(MIGRATE_BIN) status -config=dbconfig.yml -env=development

make-module:
	@go run cmd/cli/main.go make:module $(name)

seed:
	@go run cmd/seed/main.go

