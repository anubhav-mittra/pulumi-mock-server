#!/usr/bin/env bash
# Source this script to load credentials into your current shell:
#   source infra/backend/load-dev-creds.sh [SECRET_NAME] [PROJECT]
#
# Defaults: SECRET_NAME=pulumi-dev-sa, PROJECT=$(gcloud config get-value project)

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  echo "This script must be sourced so environment variables are set in your shell:"
  echo "  source $0 [SECRET_NAME] [PROJECT]"
  exit 1
fi

set -euo pipefail

SECRET_NAME="${1:-pulumi-dev-sa}"
PROJECT="${2:-$(gcloud config get-value project 2>/dev/null || echo "") }"

if ! command -v gcloud >/dev/null 2>&1; then
  echo "gcloud not found. Install Google Cloud SDK or use 'gcloud auth application-default login' instead."
  return 1 2>/dev/null || exit 1
fi

TMPFILE="$(mktemp /tmp/pulumi-creds-XXXXXX.json)"
gcloud secrets versions access latest --secret="${SECRET_NAME}" ${PROJECT:+--project="${PROJECT}"} > "${TMPFILE}"
export GOOGLE_CREDENTIALS="${TMPFILE}"
echo "GOOGLE_CREDENTIALS set to ${TMPFILE} (will be removed on shell exit)"

cleanup() {
  rm -f "${TMPFILE}"
  unset GOOGLE_CREDENTIALS
}

trap cleanup EXIT
