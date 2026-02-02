# GitHub Actions Workflows

This directory contains GitHub Actions workflows for CI/CD.

## deploy.yml

Automated testing and deployment workflow for the mock server.

### Triggers

- **Push to `develop`**: Tests and deploys to dev environment
- **Push to `main`**: Tests and deploys to prod environment
- **Pull requests**: Runs tests only (no deployment)
- **Manual dispatch**: Deploy to dev or prod on demand

### Required Secrets

Configure these secrets in GitHub repository settings:

#### Dev Environment
- `GCP_SA_KEY_DEV`: Service account JSON key
- `GCP_PROJECT_DEV`: GCP project ID
- `GCP_REGION_DEV`: GCP region (e.g., `us-central1`)
- `PULUMI_BACKEND_URL_DEV`: Pulumi backend URL (e.g., `gs://bucket/dev`)

#### Prod Environment
- `GCP_SA_KEY_PROD`: Service account JSON key
- `GCP_PROJECT_PROD`: GCP project ID
- `GCP_REGION_PROD`: GCP region (e.g., `us-central1`)
- `PULUMI_BACKEND_URL_PROD`: Pulumi backend URL (e.g., `gs://bucket/prod`)

### Workflow Steps

1. **Test**: Builds and tests the function code
2. **Lint**: Runs golangci-lint (if configured)
3. **Deploy**: Deploys infrastructure using Pulumi

### Manual Deployment

1. Go to Actions tab
2. Select "Deploy Mock Server"
3. Click "Run workflow"
4. Choose environment (dev/prod)
5. Click "Run workflow"
