# KTYA 博客后端

基于 Go + Gin + GORM 的博客系统服务端，同时为 [博客前台](../KTYA-front-blog) 和 [管理后台](../KTYA-front-admin) 提供数据。

- Go 1.24.1 / Gin v1.10.1 / GORM v1.30.0
- MySQL 8+、Redis、MinIO
- 默认端口 `8080`，统一前缀 `/api`

---

## 1. 主要功能

- **认证**：JWT 登录（前台 / 后台）、bcrypt 密码存储、邮箱验证码注册与找回密码
- **文章**：发布、编辑、删除、上下架、置顶、封面/正文图片上传、STEP 3D 文件上传
- **内容组织**：分类、标签、文章-标签多对多、归档时间线
- **展示能力**：分页列表、详情、上下篇、相关文章、热门/推荐/随机文章、标题与正文搜索、浏览量统计
- **站点配置**：轮播图、导航菜单、站点信息、背景图与头像
- **用户体系**：用户管理、角色管理（用户-角色关联）、角色列表
- **性能**：Redis 文章列表缓存（版本号失效）、浏览量按 IP 去重
- **工程化**：统一响应体与业务错误码、panic 恢复、RequestID 日志、空值/类型兜底

---

## 2. 技术栈

| 类别 | 技术 | 版本 |
| --- | --- | --- |
| 语言 | Go | 1.24.1 |
| Web 框架 | Gin | v1.10.1 |
| ORM | GORM | v1.30.0 |
| 数据库 | MySQL | 8.x+ |
| 缓存 | go-redis/v9 | v9.18.0 |
| 对象存储 | minio-go | v6.0.14 |
| 认证 | golang-jwt/v5（HS256） | v5.2.2 |
| 密码 | x/crypto/bcrypt | v0.23.0 |
| 配置 | yaml.v3 | v3.0.1 |
| 系统信息 | gopsutil/v3 | v3.24.5 |

---

## 3. 目录与文件说明

```text
go-backend/
├── main.go                  # 程序入口：读配置 → 初始化 MySQL/Redis/MinIO → 注册路由 → 启动 HTTP
├── config.yaml              # 本地运行配置（含数据库密码，不要提交）
├── config.yaml.example      # 配置模板，复制为 config.yaml 后修改
├── go.mod / go.sum          # 依赖声明
└── migrations/
    └── 001_fix_schema.sql   # 存量库修复脚本：清孤儿数据、去软删除列、类型对齐、补唯一索引与索引
```

### 3.1 internal/

```text
internal/
├── database/database.go     # GORM 连接与连接池；暴露 GetDB() 和 Transaction() 事务封装
├── router/router.go         # 统一注册 /api 下所有模块路由，公开接口与需登录接口在此分组
├── middleware/
│   ├── auth.go              # 校验 Authorization: Bearer JWT，写入 user_id/username；提供读取方法
│   └── common.go            # Recovery（panic 转 500）、RequestID、Logger 三个通用中间件
├── controller/              # HTTP 层：解析参数、调 Service、输出统一响应
├── service/                 # 业务层：查询、事务、缓存、文件上传都在这一层
└── model/                   # 数据层：GORM 实体 + 请求/响应 DTO
```

### 3.2 controller（按模块拆分）

| 文件 | 作用 |
| --- | --- |
| `article_controller.go` | 前台文章列表/详情/浏览/相关/推荐/随机/搜索/时间线；后台发布、回显、状态置顶、删除、封面上传、STEP 上传 |
| `category_controller.go` | 分类的增删改查与列表 |
| `tag_controller.go` | 标签的增删改查、分页与全量列表 |
| `user_controller.go` | 前台/后台登录、用户信息、账号列表、改密、删除、注册、邮箱验证码、角色列表、头像上传 |
| `role_controller.go` | 角色的增删改查 |
| `menu_controller.go` | 后台导航菜单的增删改查 |
| `banner_controller.go` | 轮播图列表、上传、删除、排序 |
| `website_controller.go` | 站点信息查询与更新、背景图和头像上传 |

### 3.3 service（业务实现）

| 文件 | 作用 |
| --- | --- |
| `article_service.go` | 文章聚合查询、标签关联、分页缓存、浏览量去重、发布/删除事务、文件上传 |
| `category_service.go` / `tag_service.go` | 分类与标签的常规 CRUD 及分页 |
| `user_service.go` | 登录校验、JWT 签发、用户增改删、密码修改、角色绑定 |
| `role_service.go` | 角色 CRUD；删除角色时在同一事务中清理用户-角色、角色-菜单、角色-权限关联 |
| `menu_service.go` | 菜单 CRUD 与树形组装 |
| `banner_service.go` | 轮播图上传、查询、删除 |
| `website_service.go` | 站点信息读写与图片上传 |
| `email_code_service.go` | 生成验证码 → 存 Redis → SMTP 发送 → 校验，用于注册和找回密码 |

### 3.4 model（数据结构）

| 文件 | 作用 |
| --- | --- |
| `article.go` / `article_tag.go` / `article_ip.go` | 文章实体、文章-标签关联、文章访问记录（IP 去重） |
| `category.go` / `tag.go` | 分类、标签实体 |
| `user.go` / `role.go` / `user_role.go` | 用户、角色、用户-角色关联 |
| `menu.go` / `banner.go` / `website_info.go` | 菜单、轮播图、站点信息 |
| `ip.go` | IP 归属地记录 |
| `time_type.go` | 自定义时间类型，统一 JSON 时间格式 |
| `request/` | 各模块请求 DTO（分页、登录、发布文章等） |
| `response/` | 各模块响应 DTO（文章列表项、详情、用户信息等） |

### 3.5 pkg（公共基础包）

| 文件 | 作用 |
| --- | --- |
| `config/config.go` | 读取 YAML 配置并填充默认值（端口、连接池、JWT 有效期等） |
| `constant/file.go` | 上传目录、允许的文件类型、文章状态等常量 |
| `errors/errors.go` | `AppError` 类型与业务错误码定义 |
| `response/response.go` | 统一 JSON 响应与分页结构 |
| `security/security.go` | JWT 签发/解析、bcrypt 加解密 |
| `mailer/email.go` | SMTP 发信，兼容 465 SSL 与 587 STARTTLS |
| `storage/minio.go` / `storage/redis.go` | MinIO 与 Redis 客户端初始化及上传封装 |
| `utils/` | 泛型数组工具、验证码生成、基于反射的结构体转换、UUID |

---

## 4. 快速开始

### 4.1 环境要求

Go 1.24+、MySQL 8+、Redis 6+、MinIO（可选，不启用则上传接口不可用）

### 4.2 配置

```bash
cp config.yaml.example config.yaml
```

按实际环境修改：数据库、Redis、MinIO、JWT secret、SMTP 邮箱、注册默认角色。`jwt.expire_time` 单位为小时。

> 注意：`config.yaml.example` 只包含 server/database/minio/jwt/log，Redis 与 email 两段需要参照现有 `config.yaml` 手工补上（格式见 `pkg/config/config.go`）。

### 4.3 数据库

项目**没有** AutoMigrate，需要先准备好库和表：

```sql
CREATE DATABASE ktya_blog DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
```

已有旧库时执行修复脚本（执行前务必备份）：

```bash
mysql -u root -p ktya_blog < migrations/001_fix_schema.sql
```

### 4.4 启动

```bash
go run main.go
# 或
go build -o ktya-blog && ./ktya-blog
```

服务默认监听 `0.0.0.0:8080`。

### 4.5 构建

```bash
GOOS=linux GOARCH=amd64 go build -o ktya-blog
```

### 4.6 容器化部署

仓库根目录的 `deploy/` 提供 Docker Compose 部署：本地用 `build-local.sh` 编译二进制并打包两个前端，`release.sh` 通过 SSH 上传产物，服务器只构建轻量运行时镜像。执行方式和配置说明见 [deploy/README.md](../deploy/README.md)。

---

## 5. 关键实现说明

- **分层**：Controller 只做参数与响应，业务与事务集中在 Service，模型放在 Model。
- **认证**：登录成功后签发 HS256 JWT；需登录的路由挂 `AuthRequired`，从上下文取用户身份。
- **缓存**：文章列表以 Redis 缓存，写操作递增版本号使旧缓存失效；TTL 带随机抖动，避免同时过期。
- **浏览量**：以「IP + 文章」为键在 Redis 做时间窗去重，避免刷新刷量。
- **删除策略**：统一物理删除，不使用软删除字段；删除文章、角色时同步清理关联表。
- **注册默认角色**：由 `register.default_role_key`（默认 `user`）指定，按 `sys_role.role_key` 查询角色，并与用户创建放在同一事务中，避免无角色用户。
- **上传**：图片与 STEP 文件统一走 MinIO，返回可访问 URL。

---

## 6. 已知限制

1. 数据库结构不在代码中自动创建/迁移，换环境需手工导入表结构并执行 `migrations` 脚本。
2. 数据库中存在部分 Go 侧未使用的表（如评论、点赞、收藏、留言、友链、相册、`QRTZ_*` 定时任务表等）。
3. RBAC 目前只做到「用户-角色」，路由未做角色/权限校验；`sys_permission` 等表存在但代码未接入。
4. 登录只校验账号密码，未校验用户禁用状态（`is_disable`）。
5. 前台/后台的部分页面依赖的接口（评论、点赞、收藏、留言等）未在本服务实现。
