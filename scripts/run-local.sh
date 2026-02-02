#!/bin/bash
# Quick start script for local development

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
FUNCTION_DIR="$REPO_ROOT/function"
CONFIG_PATH="$REPO_ROOT/config/mock-config.yaml"

# Check if config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: Config file not found at $CONFIG_PATH"
    exit 1
fi

# Set default values
export MOCK_CONFIG_PATH="$CONFIG_PATH"
export PORT=${PORT:-8080}
export GCP_PROJECT=${GCP_PROJECT:-${GOOGLE_CLOUD_PROJECT:-""}}

echo "Starting mock server locally..."
echo "  Config: $CONFIG_PATH"
echo "  Port: $PORT"
if [ -n "$GCP_PROJECT" ]; then
    echo "  GCP Project: $GCP_PROJECT"
else
    echo "  GCP Project: (not set - Firestore operations will fail)"
fi
echo ""

cd "$FUNCTION_DIR"

# Check if dependencies are installed
if [ ! -d "vendor" ] && [ ! -f "go.sum" ]; then
    echo "Installing dependencies..."
    go mod download
fi

# Run the function
go run .
