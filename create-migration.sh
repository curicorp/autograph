#!/bin/bash

set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "Usage: ./create-migration.sh migration_name" >&2
  exit 1
fi

MIGRATION_NAME="${1//-/_}"

goose --dir src/back-end/src/database/migrations sqlite3 ./src/back-end/src/sqlite/database.db create "$MIGRATION_NAME" sql
