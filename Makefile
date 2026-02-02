.PHONY: help install-deps run-local test build deploy-preview deploy-dev deploy-prod clean

# Default target
help:
	@echo "Available targets:"
	@echo "  install-deps    - Install all Go dependencies"
	@echo "  run-local       - Run the function locally"
	@echo "  test            - Run tests (if any)"
	@echo "  build           - Build the function binary"
	@echo "  deploy-preview  - Preview Pulumi changes"
	@echo "  deploy-dev      - Deploy to dev environment"
	@echo "  deploy-prod     - Deploy to prod environment"
	@echo "  clean           - Clean build artifacts"

# Install dependencies
install-deps:
	@echo "Installing function dependencies..."
	cd function && go mod download
	@echo "Installing Pulumi dependencies..."
	cd pulumi && go mod download

# Run function locally
run-local:
	@echo "Starting local function server..."
	cd function && \
		export MOCK_CONFIG_PATH="../config/mock-config.yaml" && \
		export PORT=8080 && \
		go run .

# Run tests
test:
	@echo "Running tests..."
	cd function && go test ./...

# Build function binary
build:
	@echo "Building function..."
	cd function && go build -o ../bin/mock-server .

# Preview Pulumi changes (requires environment setup)
deploy-preview:
	@echo "Previewing Pulumi changes..."
	@if [ -z "$$PULUMI_BACKEND_URL" ]; then \
		echo "Error: PULUMI_BACKEND_URL not set. Source infra/backend/dev.env or prod.env first"; \
		exit 1; \
	fi
	cd pulumi && pulumi preview

# Deploy to dev
deploy-dev:
	@echo "Deploying to dev environment..."
	@if [ ! -f "infra/backend/dev.env" ]; then \
		echo "Error: infra/backend/dev.env not found"; \
		exit 1; \
	fi
	@echo "Sourcing dev.env..."
	@source infra/backend/dev.env && \
		cd pulumi && \
		pulumi stack select dev || pulumi stack init dev && \
		pulumi up --yes

# Deploy to prod
deploy-prod:
	@echo "Deploying to prod environment..."
	@if [ ! -f "infra/backend/prod.env" ]; then \
		echo "Error: infra/backend/prod.env not found"; \
		exit 1; \
	fi
	@echo "Sourcing prod.env..."
	@source infra/backend/prod.env && \
		cd pulumi && \
		pulumi stack select prod || pulumi stack init prod && \
		pulumi up --yes

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f function-source.zip
	cd function && go clean
	cd pulumi && go clean
