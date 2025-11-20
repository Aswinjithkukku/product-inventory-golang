.PHONY: help install generate migrate run build test clean

help: ## Display help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

install: ## Install dependencies
	go mod download
	go mod tidy

generate: ## Generate Ent code
	go generate ./ent

migrate: ## Run database migrations
	go run cmd/api/main.go migrate

run: ## Run the application
	go run cmd/api/main.go

build: ## Build the application
	go build -o bin/api cmd/api/main.go

test: ## Run tests
	go test -v -cover ./...

clean: ## Clean build artifacts
	rm -rf bin/
