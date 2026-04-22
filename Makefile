.DEFAULT_GOAL := help
.PHONY: help run run-dev test init-docker migrate-up migrate-down migrate-create

run: ## Run the API server
	@go run ./cmd/api/

run-dev: ## Run with Air live reloader
	@air

test: ## Run tests
	@go test ./... -cover

init-docker: ## Start Docker services
	@docker-compose up -d

migrate-up: ## Apply all migrations
	@migrate -path migrations -database '$(DATABASE_URL)' up

migrate-down: ## Revert last migration
	@migrate -path migrations -database '$(DATABASE_URL)' down

migrate-create: ## Create a new migration (prompts for name)
	@read -p "Enter migration name: " name; \
	migrate create -dir migrations -ext sql $$name

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | grep ^help -v | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
