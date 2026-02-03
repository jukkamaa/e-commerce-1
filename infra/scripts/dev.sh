#!/usr/bin/env bash
set -euo pipefail # Strict mode: exit on error, undefined var, or pipe fail

# Navigate to project root (one level up from this script's directory)
cd "$(dirname "$0")/.."

# Start the infrastructure services in detached mode (-d)
# Uses the .env file from infra/env/ and the compose file from infra/
docker compose --env-file ./env/.env -f compose.yaml up -d

# Show the status of running containers
docker compose --env-file ./env/.env -f compose.yaml ps
