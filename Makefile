APP_NAME := chat-tab
APP_VERSION := 0.0.1
APP_OPERATING_SYSTEM := $(shell go env GOOS)
APP_ARCH := $(shell go env GOARCH)

.PHONY: help
help: ## list available commands
	@grep -E '^[a-zA-Z_-]+:.*?##.*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?##"}; {printf "\033[36m  %-20s\033[0m %s\n", $$1, $$2}'


.PHONY: tidy
tidy: ## help run go mod tidy in all modules
	go mod tidy

.PHONY: gen
gen: ## help run go generate ./...
	go generate ./...

.PHONY: run
run: ## run api server
	go run cmd/api/main.go

.PHONY: run-build
run-build: ## run api server and generate binary
	bin/${APP_NAME}
	
.PHONY: build
build: ## build api server and generate binary
	go build -o bin/${APP_NAME} cmd/api/main.go

.PHONY: build-debug
build-debug: ## build api server and generate binary with debug symbols
	go build -v -o bin/${APP_NAME} cmd/api/main.go

.PHONY: build-race
build-race: ## build api server and generate binary with race detector
	go build -race -ldflags="-s -w" -o bin/${APP_NAME} cmd/api/main.go

.PHONY: build-release
build-release: ## build api server and generate binary with race detector
	CGO_ENABLED=0 \
	GOOS=${APP_OPERATING_SYSTEM} \
	GOARCH=${APP_ARCH} \
	go build -ldflags="-s -w \
	-X 'main.Version=${APP_VERSION}' \
	-X 'main.OperatingSystem=${APP_OPERATING_SYSTEM}' \
	-X 'main.Architecture=${APP_ARCH}'" \
	-o bin/${APP_NAME} cmd/api/main.go