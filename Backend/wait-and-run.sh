#!/bin/sh
set -e
if ! command -v pg_isready >/dev/null 2>&1; then
  apt-get update -y
  apt-get install -y postgresql-client -qq
fi
until pg_isready -h "$DB_HOST" -p "${DB_PORT:-5432}" -U "$DB_USER"; do
  echo "Waiting for Postgres at $DB_HOST:$DB_PORT..."
  sleep 1
done
go mod tidy
go run main.go
