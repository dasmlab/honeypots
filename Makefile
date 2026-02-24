.PHONY: build run test clean docker-build docker-run docker-stop logs help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary name
BINARY_NAME=honeypot
BINARY_PATH=./bin/$(BINARY_NAME)

# Docker parameters
DOCKER_IMAGE=dasm-honeypot
DOCKER_TAG=latest
CONTAINER_NAME=dasm-honeypot

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Go binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin
	$(GOBUILD) -o $(BINARY_PATH) -v ./cmd/honeypot
	@echo "Build complete: $(BINARY_PATH)"

run: build ## Build and run the application
	@echo "Running $(BINARY_NAME)..."
	$(BINARY_PATH)

test: ## Run tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf bin/
	rm -rf logs/*.log

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-run: docker-build ## Build and run Docker container
	@echo "Running Docker container..."
	docker-compose up -d
	@echo "Container running. Check logs with: make logs"

docker-stop: ## Stop Docker container
	@echo "Stopping Docker container..."
	docker-compose down
	@echo "Container stopped"

logs: ## Show container logs
	docker-compose logs -f

docker-clean: docker-stop ## Stop and remove Docker containers/images
	@echo "Cleaning Docker artifacts..."
	docker-compose down -v
	docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG) || true
	@echo "Docker cleanup complete"

fmt: ## Format Go code
	@echo "Formatting code..."
	$(GOCMD) fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOCMD) vet ./...

lint: fmt vet ## Run linters

all: clean deps lint test build ## Clean, download deps, lint, test, and build
