#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

COMPOSE=(docker compose --env-file .env -f docker-compose.yml)

usage() {
  cat <<'EOF'
用法: ./deploy.sh <command>

命令:
  up                构建并启动全部服务（默认）
  build             只构建镜像
  ps                查看容器状态
  logs [service]    跟踪日志，可指定 backend/admin/blog/gateway/mysql/redis/minio
  restart [service] 重启服务
  down              停止并删除容器（保留数据卷目录）
  backup            备份 MySQL 到 deploy/backups/
  restore <file>    从备份文件恢复 MySQL（路径相对 deploy 目录）

首次使用:
  1. cp .env.example .env 并修改密码、域名、邮箱
  2. 把现有数据库导出为 deploy/mysql/init/00_schema.sql
  3. ./deploy.sh up
EOF
}

require_docker() {
  command -v docker >/dev/null 2>&1 || { echo "未找到 docker，请先安装 Docker Engine"; exit 1; }
  docker compose version >/dev/null 2>&1 || { echo "需要 Docker Compose v2（docker compose 子命令）"; exit 1; }
}

require_env() {
  if [ ! -f .env ]; then
    echo "缺少 deploy/.env，请先执行: cp .env.example .env，并修改其中的密码和域名"
    exit 1
  fi
}

warn_empty_schema() {
  if [ ! -d mysql/data/mysql ] && ! ls mysql/init/*.sql >/dev/null 2>&1; then
    echo "警告: 首次启动且 deploy/mysql/init 下没有 .sql 文件，数据库会是空库。"
    echo "      请先把现有库导出为 deploy/mysql/init/00_schema.sql，再重新执行。"
    echo "      如果确认要从空库开始，5 秒后继续..."
    sleep 5
  fi
}

require_artifacts() {
  if [ ! -f artifacts/backend/server ] || [ ! -d artifacts/admin ] || [ ! -d artifacts/blog ]; then
    echo "缺少 artifacts 构建产物，请先在本地执行 deploy/release.sh，或手动执行 build-local.sh 并上传"
    exit 1
  fi
}

wait_backend_healthy() {
  local cid status
  for _ in $(seq 1 45); do
    cid="$("${COMPOSE[@]}" ps -q backend 2>/dev/null || true)"
    if [ -n "$cid" ]; then
      status="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$cid" 2>/dev/null || true)"
      if [ "$status" = "healthy" ]; then
        return 0
      fi
    fi
    sleep 2
  done

  echo "backend 未在预期时间内变为 healthy，最近日志："
  "${COMPOSE[@]}" logs --tail=80 backend || true
  return 1
}

print_urls() {
  local port
  port="$(grep -E '^HTTP_PORT=' .env 2>/dev/null | head -1 | cut -d= -f2 | tr -d '\r')"
  port="${port:-80}"
  echo
  echo "部署完成："
  echo "  博客前台  http://<服务器IP>:${port}/zy/"
  echo "  管理后台  http://<服务器IP>:${port}/backend/"
  echo "  后端 API  http://<服务器IP>:${port}/api/"
  echo
  echo "常用命令: ./deploy.sh ps | ./deploy.sh logs backend | ./deploy.sh backup"
}

cmd_up() {
  require_env
  require_artifacts
  warn_empty_schema
  "${COMPOSE[@]}" up -d --build --remove-orphans
  wait_backend_healthy
  "${COMPOSE[@]}" ps
  print_urls
}

cmd_build() {
  require_env
  require_artifacts
  "${COMPOSE[@]}" build "$@"
}

cmd_down() {
  "${COMPOSE[@]}" down
}

cmd_restart() {
  "${COMPOSE[@]}" restart "$@"
}

cmd_logs() {
  "${COMPOSE[@]}" logs -f --tail=200 "$@"
}

cmd_ps() {
  "${COMPOSE[@]}" ps
}

cmd_backup() {
  require_env
  mkdir -p backups
  local ts file
  ts="$(date +%Y%m%d-%H%M%S)"
  file="backups/ktya_${ts}.sql"
  "${COMPOSE[@]}" exec -T mysql sh -c \
    'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction --routines --triggers --no-tablespaces "$MYSQL_DATABASE"' \
    > "$file"
  echo "备份完成: $file"
}

cmd_restore() {
  require_env
  local file="${1:-}"
  if [ -z "$file" ] || [ ! -f "$file" ]; then
    echo "用法: ./deploy.sh restore backups/ktya_YYYYmmdd-HHMMSS.sql"
    exit 1
  fi
  "${COMPOSE[@]}" exec -T mysql sh -c \
    'exec mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$MYSQL_DATABASE"' < "$file"
  echo "恢复完成: $file"
}

main() {
  require_docker
  local cmd="${1:-up}"
  if [ "$cmd" = "-h" ] || [ "$cmd" = "--help" ] || [ "$cmd" = "help" ]; then
    usage
    return
  fi
  require_env
  case "$cmd" in
    up) shift; cmd_up "$@" ;;
    build) shift; cmd_build "$@" ;;
    ps) cmd_ps ;;
    logs) shift; cmd_logs "$@" ;;
    restart) shift; cmd_restart "$@" ;;
    down) cmd_down ;;
    backup) cmd_backup ;;
    restore) shift; cmd_restore "$@" ;;
    *) usage; exit 1 ;;
  esac
}

main "$@"
