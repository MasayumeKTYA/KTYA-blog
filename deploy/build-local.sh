#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
ARTIFACT_DIR="$SCRIPT_DIR/artifacts"

TARGET_ARCH="${TARGET_ARCH:-amd64}"
SKIP_INSTALL="${SKIP_INSTALL:-0}"

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || { echo "缺少命令: $1"; exit 1; }
}

require_cmd go
require_cmd pnpm
require_cmd rsync

echo "==> 清理旧产物"
rm -rf "$ARTIFACT_DIR"
mkdir -p "$ARTIFACT_DIR/backend" "$ARTIFACT_DIR/admin" "$ARTIFACT_DIR/blog"

echo "==> 编译后端 (linux/$TARGET_ARCH)"
(
  cd "$ROOT_DIR/go-backend"
  CGO_ENABLED=0 GOOS=linux GOARCH="$TARGET_ARCH" \
    go build -trimpath -ldflags="-s -w" -o "$ARTIFACT_DIR/backend/server" .
)

echo "==> 构建管理后台"
(
  cd "$ROOT_DIR/KTYA-front-admin"
  if [ "$SKIP_INSTALL" != "1" ]; then
    HUSKY=0 pnpm install --frozen-lockfile
  fi
  HUSKY=0 pnpm build:vite
)
rsync -a --delete "$ROOT_DIR/KTYA-front-admin/dist/" "$ARTIFACT_DIR/admin/"

echo "==> 构建博客前台"
SHIM_DIR="$(mktemp -d)"
cleanup() { rm -rf "$SHIM_DIR"; }
trap cleanup EXIT
printf '#!/bin/sh\nexit 0\n' > "$SHIM_DIR/open"
printf '#!/bin/sh\nexit 0\n' > "$SHIM_DIR/xdg-open"
chmod +x "$SHIM_DIR/open" "$SHIM_DIR/xdg-open"
(
  cd "$ROOT_DIR/KTYA-front-blog"
  if [ "$SKIP_INSTALL" != "1" ]; then
    HUSKY=0 PATH="$SHIM_DIR:$PATH" pnpm install --frozen-lockfile
  fi
  HUSKY=0 PATH="$SHIM_DIR:$PATH" pnpm build
)
rsync -a --delete "$ROOT_DIR/KTYA-front-blog/dist/" "$ARTIFACT_DIR/blog/"

echo
echo "构建完成:"
du -sh "$ARTIFACT_DIR/backend" "$ARTIFACT_DIR/admin" "$ARTIFACT_DIR/blog"
echo "后端二进制架构: $(file "$ARTIFACT_DIR/backend/server" 2>/dev/null || echo unknown)"
