#!/usr/bin/env sh

set -eu

NAME="${1:-}"
MIGRATIONS_DIR="internal/postgres/migrations"

if [ -z "$NAME" ]; then
  echo "usage: scripts/create_migration.sh <migration_name>" >&2
  exit 1
fi

case "$NAME" in
  *[!a-z0-9_]*)
    echo "migration name must contain only lowercase letters, numbers, and underscores" >&2
    exit 1
    ;;
esac

mkdir -p "$MIGRATIONS_DIR"

LAST_NUMBER="$(find "$MIGRATIONS_DIR" -maxdepth 1 -type f -name '*.sql' -exec basename {} \; | cut -d_ -f1 | sort -n | tail -n 1)"
if [ -z "$LAST_NUMBER" ]; then
  NEXT_NUMBER="000001"
else
  LAST_NUMBER_PADDED="$(printf "%06d" "$LAST_NUMBER")"
  LAST_UP_FILE="$(find "$MIGRATIONS_DIR" -maxdepth 1 -type f -name "${LAST_NUMBER_PADDED}_*.up.sql" | head -n 1)"
  LAST_DOWN_FILE="$(find "$MIGRATIONS_DIR" -maxdepth 1 -type f -name "${LAST_NUMBER_PADDED}_*.down.sql" | head -n 1)"

  if [ -z "$LAST_UP_FILE" ] || [ -z "$LAST_DOWN_FILE" ]; then
    echo "last migration pair is incomplete for prefix ${LAST_NUMBER_PADDED}" >&2
    exit 1
  fi

  if [ ! -s "$LAST_UP_FILE" ] && [ ! -s "$LAST_DOWN_FILE" ]; then
    echo "last migration pair is still empty; fill ${LAST_UP_FILE} and ${LAST_DOWN_FILE} before creating a new migration" >&2
    exit 1
  fi

  if [ ! -s "$LAST_UP_FILE" ] || [ ! -s "$LAST_DOWN_FILE" ]; then
    echo "last migration pair is incomplete; both up and down files must have content before creating a new migration" >&2
    exit 1
  fi

  NEXT_NUMBER="$(printf "%06d" $((10#$LAST_NUMBER + 1)))"
fi

UP_FILE="$MIGRATIONS_DIR/${NEXT_NUMBER}_${NAME}.up.sql"
DOWN_FILE="$MIGRATIONS_DIR/${NEXT_NUMBER}_${NAME}.down.sql"

if [ -e "$UP_FILE" ] || [ -e "$DOWN_FILE" ]; then
  echo "migration files already exist for $NEXT_NUMBER" >&2
  exit 1
fi

touch "$UP_FILE" "$DOWN_FILE"

echo "created:"
echo "  $UP_FILE"
echo "  $DOWN_FILE"