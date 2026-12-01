#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if [ -f release.env ]; then
  # shellcheck disable=SC1091
  source release.env
fi

: "${DEPLOY_HOST:?请在 deploy/release.env 中配置 DEPLOY_HOST}"
DEPLOY_USER="${DEPLOY_USER:-root}"
DEPLOY_PORT="${DEPLOY_PORT:-22}"
DEPLOY_PATH="${DEPLOY_PATH:-/opt/ktya-blog}"
TARGET_ARCH="${TARGET_ARCH:-amd64}"
SKIP_BUILD="${SKIP_BUILD:-0}"

SSH_CMD=(ssh -p "$DEPLOY_PORT" "$DEPLOY_USER@$DEPLOY_HOST")
REMOTE_DEPLOY="$DEPLOY_PATH/deploy"

if [ "$SKIP_BUILD" != "1" ]; then
  TARGET_ARCH="$TARGET_ARCH" "$SCRIPT_DIR/build-local.sh"
else
  echo "==> 跳过构建，使用现有 artifacts"
fi

if [ ! -f artifacts/backend/server ] || [ ! -d artifacts/admin ] || [ ! -d artifacts/blog ]; then
  echo "缺少 artifacts，请先执行 ./build-local.sh"
  exit 1
fi

echo "==> 准备服务器目录 $REMOTE_DEPLOY"
"${SSH_CMD[@]}" "mkdir -p '$REMOTE_DEPLOY/artifacts' '$REMOTE_DEPLOY/runtime' '$REMOTE_DEPLOY/gateway' '$REMOTE_DEPLOY/frontend' '$REMOTE_DEPLOY/backend' '$REMOTE_DEPLOY/config' '$REMOTE_DEPLOY/mysql/init'"

if ! "${SSH_CMD[@]}" "test -f '$REMOTE_DEPLOY/.env'"; then
  echo "服务器缺少 $REMOTE_DEPLOY/.env"
  echo "请先把 deploy/.env.example 上传为该文件并修改密码、域名、SMTP，再重新执行。"
  exit 1
fi

echo "==> 上传产物与部署文件"
rsync -az --delete \
  --exclude '.env' \
  --exclude 'release.env' \
  --exclude 'mysql/data' \
  --exclude 'minio/data' \
  --exclude 'redis/data' \
  --exclude 'backups' \
  --exclude 'mysql/init/*.sql' \
  -e "ssh -p $DEPLOY_PORT" \
  "$SCRIPT_DIR/" "$DEPLOY_USER@$DEPLOY_HOST:$REMOTE_DEPLOY/"

echo "==> 服务器构建并启动容器"
"${SSH_CMD[@]}" "cd '$REMOTE_DEPLOY' && ./deploy.sh up"

echo
echo "发布完成: http://$DEPLOY_HOST/zy/ 与 http://$DEPLOY_HOST/backend/"
