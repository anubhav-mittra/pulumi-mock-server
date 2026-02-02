# Dev backend credentials

Recommended patterns:
- Do NOT commit service account key files into git.
- Prefer using Secret Manager + short-lived files (see `load-dev-creds.sh`).
- For interactive dev, prefer ADC: `gcloud auth application-default login` and unset `GOOGLE_CREDENTIALS`.

Quick start (local):
1. Install and authenticate gcloud.
2. Source the loader to fetch secret into a temporary file:
   `source infra/backend/load-dev-creds.sh pulumi-dev-sa [project-id]`
3. Proceed with Pulumi commands (pulumi login, pulumi stack select, pulumi up).
4. The temporary key file will be deleted automatically when you close the shell.
