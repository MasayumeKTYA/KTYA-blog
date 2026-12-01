#!/bin/sh
set -eu

TEMPLATE=/app/config.yaml.tpl
TARGET=/app/config.yaml

if [ ! -f "$TEMPLATE" ]; then
  echo "missing $TEMPLATE, mount deploy/config/config.yaml.tpl into the container" >&2
  exit 1
fi

: "${DB_HOST:?DB_HOST is required}"
: "${DB_NAME:?DB_NAME is required}"
: "${DB_USER:?DB_USER is required}"
: "${DB_PASSWORD:?DB_PASSWORD is required}"
: "${JWT_SECRET:?JWT_SECRET is required}"

envsubst '${DB_HOST} ${DB_PORT} ${DB_USER} ${DB_PASSWORD} ${DB_NAME} ${REDIS_ADDR} ${REDIS_PASSWORD} ${MINIO_HOST} ${MINIO_PORT} ${MINIO_ROOT_USER} ${MINIO_ROOT_PASSWORD} ${MINIO_BUCKET} ${MINIO_PUBLIC_URL} ${JWT_SECRET} ${SMTP_HOST} ${SMTP_PORT} ${SMTP_USERNAME} ${SMTP_PASSWORD} ${SMTP_FROM_NAME} ${DEFAULT_ROLE_KEY}' < "$TEMPLATE" > "$TARGET"

exec /app/server
