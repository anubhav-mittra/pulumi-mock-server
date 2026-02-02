# Mock HTTP API Server on GCP Cloud Functions Gen 2

A configurable mock HTTP API server deployed on Google Cloud Platform using Cloud Functions Gen 2, with infrastructure managed by Pulumi (Go).

## Features

- **Single Cloud Function**: One HTTP-triggered Cloud Function (Gen 2) serves all routes
- **YAML-based Configuration**: Define routes, responses, delays, and Firestore operations via `config/mock-config.yaml`
- **Firestore Integration**: Optional Firestore read/write operations per route
- **Low Latency**: Optimized for fast responses with configurable artificial delays
- **Pulumi Infrastructure**: Infrastructure as Code using Pulumi with Go
- **GCS Backend**: Pulumi state stored in Google Cloud Storage (not Pulumi Cloud)
- **Environment Support**: Separate configurations for dev and prod environments

## Repository Structure

```
mock-server/
├── function/              # Cloud Function source code
│   ├── main.go           # Entry point and initialization
│   ├── handler.go        # HTTP request handler and Firestore operations
│   ├── config.go         # Configuration loading and route matching
│   └── go.mod            # Go dependencies
├── config/
│   └── mock-config.yaml  # Route definitions and mock responses
├── pulumi/               # Pulumi infrastructure code
│   ├── Pulumi.yaml       # Pulumi project configuration
│   ├── Pulumi.dev.yaml   # Dev environment configuration
│   ├── Pulumi.prod.yaml  # Prod environment configuration
│   ├── main.go           # Infrastructure definition
│   └── go.mod            # Go dependencies
├── infra/
│   └── backend/          # Backend environment configurations
│       ├── dev.env       # Dev environment variables
│       └── prod.env      # Prod environment variables
├── scripts/              # Helper scripts
│   ├── run-local.sh      # Local development script
│   └── test-endpoints.sh # Endpoint testing script
├── .github/
│   └── workflows/
│       └── deploy.yml    # GitHub Actions CI/CD workflow
├── Makefile              # Make targets for common tasks
└── README.md
```

## Quick Start

### Local Development
```bash
# Install dependencies
make install-deps

# Run locally
make run-local
# or
./scripts/run-local.sh

# Test endpoints (in another terminal)
./scripts/test-endpoints.sh
```

### Deploy to GCP
```bash
# Setup backend (one-time)
source infra/backend/dev.env
pulumi login gs://your-bucket/dev

# Deploy
cd pulumi
pulumi stack select dev
pulumi up
```

### GitHub Actions
1. Configure secrets (see [GitHub Actions Setup](#github-actions-cicd))
2. Push to `develop` (deploys to dev) or `main` (deploys to prod)
3. Or use "Run workflow" for manual deployment

## Prerequisites

1. **Google Cloud Platform Account** with a project
2. **Pulumi CLI** installed ([installation guide](https://www.pulumi.com/docs/get-started/install/))
3. **Go 1.21+** installed
4. **gcloud CLI** installed and authenticated
5. **Google Cloud Storage bucket** for Pulumi state (create manually or via script)

## Setup

### 1. Create GCS Bucket for Pulumi State

Create a Google Cloud Storage bucket to store Pulumi state:

```bash
# For dev environment
gsutil mb -p your-dev-project-id gs://your-dev-project-pulumi-state
gsutil versioning set on gs://your-dev-project-pulumi-state

# For prod environment
gsutil mb -p your-prod-project-id gs://your-prod-project-pulumi-state
gsutil versioning set on gs://your-prod-project-pulumi-state
```

### 2. Configure Backend Environment

Edit the environment files in `infra/backend/`:

**`infra/backend/dev.env`:**
```bash
export PULUMI_BACKEND_URL="gs://your-dev-project-pulumi-state/dev"
export GOOGLE_CREDENTIALS="/path/to/dev-service-account-key.json"
export GOOGLE_PROJECT="your-dev-project-id"
export GOOGLE_REGION="us-central1"
```

**`infra/backend/prod.env`:**
```bash
export PULUMI_BACKEND_URL="gs://your-prod-project-pulumi-state/prod"
export GOOGLE_CREDENTIALS="/path/to/prod-service-account-key.json"
export GOOGLE_PROJECT="your-prod-project-id"
export GOOGLE_REGION="us-central1"
```

### 3. Initialize Pulumi Backend

For dev environment:
```bash
source infra/backend/dev.env
pulumi login gs://your-dev-project-pulumi-state/dev
cd pulumi
pulumi stack init dev  # or select existing: pulumi stack select dev
```

For prod environment:
```bash
source infra/backend/prod.env
pulumi login gs://your-prod-project-pulumi-state/prod
cd pulumi
pulumi stack init prod  # or select existing: pulumi stack select prod
```

### 4. Configure Pulumi Stack

Update `Pulumi.dev.yaml` and `Pulumi.prod.yaml` with your project details:

```yaml
config:
  gcp:project: your-dev-project-id
  pulumi-mock-server:functionName: mock-server-dev
  pulumi-mock-server:region: us-central1
```

Note: The `project` config key should match your GCP project ID.

### 5. Install Dependencies

```bash
# Install function dependencies
cd function
go mod download

# Install Pulumi dependencies
cd ../pulumi
go mod download
```

## Configuration

### Adding New Endpoints

Edit `config/mock-config.yaml` to add new routes. Each route defines:

- **method**: HTTP method (GET, POST, PUT, DELETE, etc.)
- **path**: URL path (e.g., `/api/users`)
- **status**: HTTP status code (200, 201, 404, 500, etc.)
- **headers**: Optional response headers
- **body**: Response body (JSON object)
- **bodyFile**: Path to a JSON (or YAML) file relative to `config/` that will be parsed and used as the response body (useful for large bodies)
- **delay**: Optional artificial delay (e.g., "100ms", "1s")
- **firestore**: Optional Firestore operations

Notes:
- `bodyFile` is resolved relative to the configuration file directory (e.g., `bodies/users.json`), parsed at startup, and stored into the route's `body` so the function returns the content as JSON at runtime.
- Keep `body` for small inline responses; use `bodyFile` for larger payloads (files in `config/bodies/`).

Example:

```yaml
routes:
  - method: GET
    path: /api/products
    status: 200
    delay: 150ms
    body:
      products:
        - id: 1
          name: "Product A"
          price: 29.99
        - id: 2
          name: "Product B"
          price: 39.99

  - method: POST
    path: /api/products
    status: 201
    body:
      message: "Product created"
      id: 123

  # Firestore read example
  - method: GET
    path: /api/data
    status: 200
    firestore:
      read:
        collection: "products"
        document: "product-123"
        # Optional: read specific field
        # field: "name"

  # Firestore write example (with request fields written to Firestore)
  - method: POST
    path: /api/data
    status: 200
    firestore:
      write:
        collection: "products"
        document: "product-123"
        data:
          name: "New Product"
          price: 49.99
          created_at: "2026-02-02T00:00:00Z"
        # requestFields selects parts of the incoming request to be written as fields
        # Supported selectors: "body", "header:<Name>", "query:<name>", "method", "path", "remote_addr"
        requestFields:
          - "body"
          - "header:X-Request-ID"
          - "query:trace_id"
    body:
      message: "Data written successfully"
```

### Route Matching

Routes are matched based on exact HTTP method and path. The first matching route is used. Path parameters or wildcards are not supported - use exact paths.

## Deployment

### Deploy Infrastructure

```bash
# Set up environment
source infra/backend/dev.env  # or prod.env for production
cd pulumi

# Preview changes
pulumi preview

# Deploy
pulumi up
```

After deployment, Pulumi will output the function URL:

```
Outputs:
  functionUrl: "https://mock-server-dev-xxxxx-uc.a.run.app"
```

### Permanent Function URL

Cloud Functions Gen 2 provides a **permanent URL** that doesn't change between deployments. The URL format is:

```
https://{function-name}-{hash}-{region}.a.run.app
```

This URL remains stable as long as the function name doesn't change. You can:
- Use this URL directly in your applications
- Set up custom domains (via Cloud Run domain mapping)
- Configure CORS headers in your route definitions

### Updating Function Code

After modifying function code or configuration:

1. Update `config/mock-config.yaml` if needed
2. Redeploy:
   ```bash
   source infra/backend/dev.env
   cd pulumi
   pulumi up
   ```

The function will be rebuilt and redeployed automatically. The URL remains the same.

## GitHub Actions CI/CD

### Overview

The repository includes a GitHub Actions workflow (`.github/workflows/deploy.yml`) for automated testing and deployment. The workflow:

- **Automatically tests** code on every push and pull request
- **Deploys to dev** when pushing to `develop` branch
- **Deploys to prod** when pushing to `main` branch
- **Supports manual deployment** via GitHub Actions UI

### Setup GitHub Actions

#### 1. Configure GitHub Secrets

Go to your GitHub repository → Settings → Secrets and variables → Actions, and add the following secrets:

**For Dev Environment:**
- `GCP_SA_KEY_DEV`: Service account JSON key for dev GCP project
- `GCP_PROJECT_DEV`: Dev GCP project ID
- `GCP_REGION_DEV`: GCP region (e.g., `us-central1`)
- `PULUMI_BACKEND_URL_DEV`: Pulumi backend URL (e.g., `gs://your-dev-bucket/dev`)

**For Prod Environment:**
- `GCP_SA_KEY_PROD`: Service account JSON key for prod GCP project
- `GCP_PROJECT_PROD`: Prod GCP project ID
- `GCP_REGION_PROD`: GCP region (e.g., `us-central1`)
- `PULUMI_BACKEND_URL_PROD`: Pulumi backend URL (e.g., `gs://your-prod-bucket/prod`)

#### 2. Create Service Account Keys

Create service accounts with appropriate permissions:

```bash
# For dev
gcloud iam service-accounts create github-actions-dev \
  --display-name="GitHub Actions Dev" \
  --project=your-dev-project-id

gcloud projects add-iam-policy-binding your-dev-project-id \
  --member="serviceAccount:github-actions-dev@your-dev-project-id.iam.gserviceaccount.com" \
  --role="roles/owner"

gcloud iam service-accounts keys create github-actions-dev-key.json \
  --iam-account=github-actions-dev@your-dev-project-id.iam.gserviceaccount.com \
  --project=your-dev-project-id

# Copy the JSON content and add it as GCP_SA_KEY_DEV secret in GitHub
```

Repeat for prod environment.

#### 3. Workflow Behavior

The workflow automatically:

- **On push to `develop` branch**: Runs tests and deploys to dev
- **On push to `main` branch**: Runs tests and deploys to prod
- **On pull requests**: Runs tests only (no deployment)
- **Manual trigger**: Use "Run workflow" button to deploy to dev or prod

#### 4. Manual Deployment via GitHub Actions

1. Go to Actions tab in GitHub
2. Select "Deploy Mock Server" workflow
3. Click "Run workflow"
4. Choose environment (dev or prod)
5. Click "Run workflow"

#### 5. View Deployment Status

- Check the Actions tab for workflow runs
- View logs for each step
- Function URL is output at the end of successful deployments

### Using Makefile (Optional)

The repository includes a `Makefile` for convenience:

```bash
# Install all dependencies
make install-deps

# Run function locally
make run-local

# Preview Pulumi changes
make deploy-preview  # Requires environment setup

# Deploy to dev
make deploy-dev

# Deploy to prod
make deploy-prod

# Clean build artifacts
make clean
```

## Local Development

### Prerequisites for Local Development

1. **Install Go 1.21+**: [Download Go](https://go.dev/dl/)
2. **Install Pulumi CLI**: [Installation guide](https://www.pulumi.com/docs/get-started/install/)
3. **Install gcloud CLI**: [Installation guide](https://cloud.google.com/sdk/docs/install)
4. **Authenticate with GCP**:
   ```bash
   gcloud auth login
   gcloud auth application-default login
   ```

### Running the Function Locally

#### Option 1: Using Go Run (Simple)

1. **Navigate to function directory:**
   ```bash
   cd function
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Set environment variables:**
   ```bash
   export GCP_PROJECT="your-project-id"  # Optional, only needed for Firestore
   export MOCK_CONFIG_PATH="../config/mock-config.yaml"
   export PORT="8080"
   ```

4. **Run the function:**
   ```bash
   go run .
   ```

5. **Test endpoints in another terminal:**
   ```bash
   # Health check
   curl http://localhost:8080/api/health
   
   # Get users
   curl http://localhost:8080/api/users
   
   # Create user
   curl -X POST http://localhost:8080/api/users \
     -H "Content-Type: application/json" \
     -d '{"name": "Test User"}'
   
   # Test with delay
   time curl http://localhost:8080/api/users
   
   # Test error endpoint
   curl http://localhost:8080/api/error
   ```

#### Option 2: Using Functions Framework (Recommended for Cloud Functions)

The Functions Framework provides a more accurate local testing environment that matches Cloud Functions behavior:

1. **Install Functions Framework:**
   ```bash
   go install github.com/GoogleCloudPlatform/functions-framework-go/cmd/functions-framework@latest
   ```

2. **Run with Functions Framework:**
   ```bash
   cd function
   export FUNCTION_TARGET=MockHandler
   export MOCK_CONFIG_PATH="../config/mock-config.yaml"
   export GCP_PROJECT="your-project-id"  # Optional, for Firestore
   functions-framework
   ```

   Or specify port explicitly:
   ```bash
   functions-framework --port=8080
   ```

3. **Test endpoints** (same as Option 1)

#### Option 3: Using Makefile (Convenience)

Create a `Makefile` in the repository root (see below) and run:
```bash
make run-local
```

### Testing Firestore Operations Locally

To test Firestore operations:

1. **Ensure Firestore is enabled** in your GCP project:
   ```bash
   gcloud firestore databases list --project=your-project-id
   ```

2. **Set up Application Default Credentials:**
   ```bash
   gcloud auth application-default login
   export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account-key.json"
   ```

3. **Set GCP project:**
   ```bash
   export GCP_PROJECT="your-project-id"
   # or
   export GOOGLE_CLOUD_PROJECT="your-project-id"
   ```

4. **Create test data** (optional):
   ```bash
   gcloud firestore documents create \
     --collection=mock_data \
     --document=example \
     --data='{"key":"value","timestamp":"2026-02-02T00:00:00Z"}' \
     --project=your-project-id
   ```

5. **Run the function** and test Firestore endpoints:
   ```bash
   # Read from Firestore
   curl http://localhost:8080/api/data
   
   # Write to Firestore
   curl -X POST http://localhost:8080/api/data \
     -H "Content-Type: application/json"
   ```

### Local Development Workflow

1. **Make changes** to function code or `config/mock-config.yaml`
2. **Test locally** using one of the methods above
3. **Verify routes** work as expected
4. **Commit changes** to git
5. **Deploy** via Pulumi or GitHub Actions

### Debugging Tips

- **Check logs**: The function logs to stdout/stderr, visible in your terminal
- **Verify config loading**: Check that `config/mock-config.yaml` is found (logs show route count)
- **Test route matching**: Use exact method and path as defined in config
- **Firestore errors**: Check GCP project ID and credentials are set correctly
- **Port conflicts**: Change `PORT` environment variable if 8080 is in use

### Quick Start Scripts

The repository includes helper scripts in the `scripts/` directory:

**Run locally:**
```bash
# Using the script (recommended)
./scripts/run-local.sh

# Or with custom port/project
PORT=3000 GCP_PROJECT=your-project-id ./scripts/run-local.sh
```

**Test endpoints:**
```bash
# In another terminal, test all endpoints
./scripts/test-endpoints.sh

# Or test against a different URL
BASE_URL=https://your-function-url.a.run.app ./scripts/test-endpoints.sh
```

These scripts handle dependency installation and provide helpful output.

## Firestore Setup

Firestore (Native mode) is optional. If you use Firestore operations in your routes:

1. **Enable Firestore** in your GCP project (if not already enabled)
2. **Create collections and documents** as needed
3. The Pulumi code automatically grants the function's service account the `roles/datastore.user` role

To manually create test data:

```bash
# Using gcloud
gcloud firestore documents create \
  --collection=mock_data \
  --document=example \
  --data='{"key":"value","timestamp":"2026-02-02T00:00:00Z"}' \
  --project=your-project-id
```

## Architecture

### Infrastructure Components

1. **Cloud Function Gen 2**: HTTP-triggered function with:
   - Min instances: 1 (always warm)
   - Max instances: 3
   - Memory: 256Mi
   - Timeout: 60 seconds

2. **Service Account**: Dedicated service account for the function with Firestore access

3. **APIs Enabled**:
   - Cloud Functions API
   - Cloud Build API
   - Cloud Run API
   - Firestore API

### Request Flow

1. HTTP request arrives at Cloud Function URL
2. Function loads configuration from `config/mock-config.yaml` (cached after first load)
3. Route matching based on method + path
4. Optional delay applied
5. Optional Firestore operations (read/write)
6. Response returned with configured status, headers, and body

## Troubleshooting

### Function Not Found (404)

- Verify the route path matches exactly (case-sensitive)
- Check that the route is defined in `mock-config.yaml`
- Ensure the configuration file was deployed correctly

### Firestore Errors

- Verify Firestore is enabled in your GCP project
- Check that the service account has `roles/datastore.user` permission
- Ensure the collection and document exist (for read operations)
- Check Cloud Function logs: `gcloud functions logs read mock-server-dev --gen2`

### Deployment Issues

- Verify all required APIs are enabled
- Check that the GCS bucket for sources exists: `{project-number}-gcf-sources`
- Ensure service account has necessary permissions
- Review Pulumi preview output for errors

### View Logs

```bash
# Cloud Function logs
gcloud functions logs read mock-server-dev --gen2 --region=us-central1

# Or via Cloud Console
# Cloud Functions > mock-server-dev > Logs
```

## Assumptions

1. **Pulumi backend is pre-configured**: The GCS bucket for Pulumi state exists and is accessible
2. **GCP project exists**: The target GCP project is already created
3. **Service account credentials**: Appropriate service account keys are available for Pulumi operations
4. **Go 1.21+**: The code uses Go 1.21 features
5. **Firestore Native mode**: If using Firestore, it's in Native mode (not Datastore mode)

## Limitations

- Route matching is exact (no path parameters or wildcards)
- Configuration is loaded at startup (restart required for config changes)
- Single function handles all routes (no separate functions per endpoint)
- No authentication/authorization built-in (add via Cloud Functions IAM or API Gateway if needed)

## Security Considerations

- The function URL is publicly accessible by default
- Consider adding authentication/authorization for production use
- Use Cloud Functions IAM to restrict access if needed
- Store sensitive configuration in Secret Manager (not in YAML)
- Rotate service account keys regularly

## Cost Optimization

- **Min instances = 1**: Ensures low latency but incurs cost for idle time
- **Max instances = 3**: Limits scaling to control costs
- Consider adjusting based on traffic patterns
- Monitor Cloud Function metrics in GCP Console

## License

This project is provided as-is for demonstration and development purposes.
