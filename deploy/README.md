# 一键部署（本地构建 + SSH 上传 + 服务器 Docker）

本机负责编译 Go 二进制、打包两个前端，`release.sh` 通过 rsync 上传产物，服务器只用 Docker 构建轻量运行时镜像。服务器不需要安装 Go、Node、pnpm。

## 访问路径

```text
浏览器
├── /zy/       → blog   容器（博客前台 dist）
├── /backend/  → admin  容器（管理后台 dist）
├── /api/      → backend 容器（Go 二进制，:8080）
├── /wapi/     → backend 容器（预留）
└── /files/    → minio 容器（图片与文件公开读）
```

默认只暴露宿主机 `80` 端口，其他服务都在 Docker 内部网络。

## 目录结构

```text
deploy/
├── build-local.sh             # 本地构建后端 + 两个前端，输出到 artifacts/
├── release.sh                 # 构建 → rsync 上传 → 远程 docker compose up
├── release.env.example        # 服务器地址、目录、目标架构（复制为 release.env）
├── docker-compose.yml         # 运行时编排
├── deploy.sh                  # 服务器端运维脚本
├── .env.example               # 运行时环境变量（服务器上使用）
├── artifacts/                 # 本地产物（已 gitignore）
│   ├── backend/server
│   ├── admin/
│   └── blog/
├── runtime/                   # 只复制产物的运行时 Dockerfile
│   ├── backend.Dockerfile
│   ├── admin.Dockerfile
│   └── blog.Dockerfile
├── backend/docker-entrypoint.sh
├── config/config.yaml.tpl
├── frontend/*.nginx.conf
├── gateway/nginx.conf
├── mysql/init/                # 数据库备份放这里
├── mysql/data/                # 运行时生成
├── redis/data/
├── minio/data/
└── backups/
```

## 前置要求

**本地**

- Go 1.24+
- Node 22、pnpm 11、rsync、ssh

**服务器**

- Docker Engine 24+、Docker Compose v2.20+
- 能访问 Docker Hub（或已配置镜像加速）

## 首次部署

### 1. 服务器准备配置与数据库

```bash
ssh root@服务器IP "mkdir -p /opt/ktya-blog/deploy/mysql/init"

# 上传环境变量模板，然后在服务器上修改
scp deploy/.env.example root@服务器IP:/opt/ktya-blog/deploy/.env
ssh root@服务器IP "vim /opt/ktya-blog/deploy/.env"

# 上传旧库备份
scp 00_schema.sql root@服务器IP:/opt/ktya-blog/deploy/mysql/init/
```

`.env` 中必须修改所有 `change-me-*` 密码、`PUBLIC_BASE_URL`、`SMTP_*`，`JWT_SECRET` 可用 `openssl rand -hex 32` 生成。

导出数据库时不要加 `--databases`：

```bash
mysqldump -u root -p \
  --single-transaction --routines --triggers --no-tablespaces \
  --default-character-set=utf8mb4 \
  ktya_blog > 00_schema.sql
```

### 2. 本地配置服务器地址

```bash
cd deploy
cp release.env.example release.env
vim release.env
```

```bash
DEPLOY_HOST=服务器IP
DEPLOY_USER=root
DEPLOY_PORT=22
DEPLOY_PATH=/opt/ktya-blog
TARGET_ARCH=amd64
```

x86 服务器用 `amd64`，ARM 服务器用 `arm64`。

### 3. 发布

```bash
chmod +x build-local.sh release.sh deploy.sh
./release.sh
```

脚本依次执行：

1. 交叉编译 `linux/amd64` 后端二进制
2. 构建管理后台与博客前台 `dist`
3. rsync 上传 `artifacts/` 和部署文件
4. SSH 到服务器执行 `./deploy.sh up`

完成后访问：

- 博客前台 `http://服务器IP/zy/`
- 管理后台 `http://服务器IP/backend/`
- 后端接口 `http://服务器IP/api/`

## 日常使用

```bash
# 完整发布：重新构建 + 上传 + 服务器更新
./release.sh

# 跳过构建，只重新上传现有 artifacts
SKIP_BUILD=1 ./release.sh

# 跳过 pnpm install，加快构建
SKIP_INSTALL=1 ./build-local.sh

# 只构建，不上传
TARGET_ARCH=amd64 ./build-local.sh
```

服务器上的运维命令：

```bash
cd /opt/ktya-blog/deploy
./deploy.sh ps
./deploy.sh logs backend
./deploy.sh restart backend
./deploy.sh backup
./deploy.sh restore backups/ktya_20260101-120000.sql
./deploy.sh down
```

## 配置说明

后端配置不打包进镜像。容器启动时会把 `config/config.yaml.tpl` 用环境变量渲染成 `/app/config.yaml`。

- 密码、JWT、SMTP 统一放在服务器上的 `deploy/.env`
- 修改 `.env` 后在服务器执行 `./deploy.sh up`
- `release.sh` 不会覆盖服务器上的 `.env` 和 `mysql/init/*.sql`

## HTTPS

网关只监听 HTTP，推荐：

1. 云厂商负载均衡 / CDN 配置 443，回源到服务器 80。
2. 服务器已有 Nginx：把 `.env` 的 `HTTP_PORT` 改为 `8080`，宿主 Nginx 监听 443 后反代到 `http://127.0.0.1:8080`，用 certbot 管理证书。

## 注意事项

1. `artifacts/` 是本地产物，已在 `.gitignore` 中忽略；服务器上也不需要源码。
2. `mysql/init` 只在 `mysql/data` 为空时执行，之后重启不会重复导入。
3. MySQL 镜像固定为 `9.2`；如果备份来自其他大版本，请同步修改 `docker-compose.yml`。拉取失败可改用 `mysql:9.2.0` 或 `mysql:8.4`。
4. `PUBLIC_BASE_URL` 用于拼接 MinIO 图片地址，必须是对外可访问地址。
5. 管理后台构建产物包含一个根路径 `/_app.config.js`，网关已单独代理，避免子路径部署 404。
6. 服务器不再编译源码，只执行 `COPY artifacts/...`；项目里原来的源码构建 Dockerfile 已移除。
7. `service_completed_successfully` 依赖较新的 Compose，旧版本请升级。

## 常见问题

**提示缺少 artifacts**

先执行 `./release.sh`，或 `./build-local.sh` 后再发布。

**容器启动报 `exec format error`**

后端二进制架构和服务器不一致。x86 服务器设置 `TARGET_ARCH=amd64`，ARM 服务器设置 `arm64`，重新构建。

**backend 一直 unhealthy**

```bash
./deploy.sh logs backend
```

常见原因是数据库为空或 `.env` 中账号密码与 MySQL 配置不一致。

**图片 404**

检查 `.env` 的 `PUBLIC_BASE_URL`，并确认 `/files/` 可访问。

**刷新后台页面 404**

确认访问路径带 `/backend/` 或 `/zy/` 前缀；网关和前端 Nginx 已配置 history 回退。
