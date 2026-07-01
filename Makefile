.PHONY: help
help: ## List available commands
	@grep -E '^[a-zA-Z_-]+:.*?##.*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?##"}; {printf "\033[36m  %-20s\033[0m %s\n", $$1, $$2}'


.PHONY: tidy
tidy: ## Help run go mod tidy in all modules
	go mod tidy

.PHONY: run
run: ## Help run api server
	go run cmd/api/main.go

.PHONY: gen
gen: ## Help generate code
	go generate ./...