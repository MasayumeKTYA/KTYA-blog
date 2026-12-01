# KTYA 博客管理后台

基于 Vue 3 + Ant Design Vue 的博客管理后台，配套 [go-backend](../go-backend) 使用，负责文章、分类、标签、用户、角色、菜单、站点配置等内容的日常维护。

- 构建工具：Mist（Vite 封装）+ Nitro
- 开发端口：`6678`，接口代理 `/api` → `http://127.0.0.1:8080`
- 部署子路径：`/backend`

---

## 1. 主要功能

- **登录与鉴权**：账号密码登录，token 本地持久化，过期自动跳转登录页
- **动态路由**：登录后拉取用户信息与后端菜单，转换为路由并注入，刷新不丢失
- **多标签页**：页面页签切换、关闭、右键菜单，配合 keep-alive 缓存
- **主题与国际化**：明暗主题切换、Ant Design 主题变量、中文/英文文案
- **博客管理**：文章、分类、标签、评论、收藏、留言、友链、相册、树洞、黑名单、站点信息
- **系统管理**：用户、角色、权限、菜单、IP 记录、操作/登录日志、服务器监控
- **数据大屏**：独立全屏页面，使用 G2Plot 展示统计图表
- **通用能力**：图片压缩后上传、3D STEP 模型预览、虚拟列表、分页容器封装

---

## 2. 技术栈

| 类别 | 技术 |
| --- | --- |
| 框架 | Vue 3.3 + TypeScript |
| 构建 | Mist / Vite 4 / Nitro |
| UI | Ant Design Vue 4 + @ant-design/icons-vue |
| 样式 | UnoCSS、CSS 变量主题 |
| 状态 | Pinia |
| 路由 | Vue Router 4（静态 + 动态） |
| 请求 | Axios |
| 图表 | @antv/g2plot、@antv/l7 |
| 编辑器 | md-editor-v3 |
| 3D | Three.js + occt-import-js（Web Worker 解析） |
| 其他 | vue-i18n、dayjs、lodash-es、vue-draggable-plus |

---

## 3. 目录与文件说明

```text
KTYA-front-admin/
├── index.html
├── vite.config.ts            # 开发端口 6678、/api 代理、别名、分包
├── mist.config.ts            # Mist（Nitro）构建与部署配置
├── unocss.config.ts          # 原子类配置
├── tsconfig.json / types/    # TS 与全局类型
├── plugins/                  # 自定义 Vite 插件（自动导入、SVG 图标等）
├── themes/                   # 主题变量
├── scripts/                  # 目录树生成、UnoCSS 预生成等辅助脚本
├── Dockerfile / default.conf # 容器与 Nginx 配置
├── vercel.json               # Vercel 部署配置
├── .env / .env.development / .env.production
└── src/
```

### 3.1 入口与全局

| 文件 | 作用 |
| --- | --- |
| `src/main.ts` | 应用入口：注册 Pinia、路由、全局组件、指令与样式 |
| `src/App.vue` | 根组件，挂载布局与全局 Provider |
| `src/types/` | 全局类型声明（含 occt-import-js 类型补丁） |

### 3.2 api（按业务域拆分的请求函数）

| 目录/文件 | 作用 |
| --- | --- |
| `api/common/` | 登录、当前用户、菜单、公共类型 |
| `api/blog/` | 文章、分类、标签、评论、收藏、留言、友链、相册、树洞、黑名单、站点信息 |
| `api/user/`、`api/role/`、`api/permission/`、`api/log/`、`api/server/` | 用户、角色、权限、日志、服务器监控 |

### 3.3 components（通用组件）

| 目录 | 作用 |
| --- | --- |
| `access/` | 根据权限码控制内容显示 |
| `layout/`、`page-container/` | 页面骨架与统一页容器 |
| `base-loading/`、`modal/` | 加载态、通用弹窗 |
| `token-provider/` | 将 Ant Design 主题 token 同步为 CSS 变量 |
| `user-avatar/`、`select-lang/` | 头像、语言切换 |
| `virtual-list/` | 长列表虚拟滚动 |
| `footer-tool-bar/`、`doc-link/`、`github-link/`、`gitee-link/` | 页脚工具与文档外链 |

### 3.4 composables（组合式逻辑）

| 文件 | 作用 |
| --- | --- |
| `access.ts` | 权限判断逻辑，供组件与指令复用 |
| `authorization.ts` | token 的读写与过期判断 |
| `api.ts` | 请求实例的上下文封装 |
| `theme.ts`、`antd-token.ts` | 主题切换与 AntD token 处理 |
| `i18n-locale.ts`、`meta-title.ts` | 多语言切换、页面标题 |
| `current-route.ts`、`loading.ts`、`query-breakpoints.ts` | 当前路由、全局 loading、响应式断点 |

### 3.5 directive / enums / config

| 文件 | 作用 |
| --- | --- |
| `directive/access.ts` | `v-access` 按钮级权限指令 |
| `directive/loading.ts` | 元素级 loading 指令 |
| `enums/http-enum.ts` | 请求方法、Content-Type 枚举 |
| `enums/loading-enum.ts` | loading 状态枚举 |
| `config/default-setting.ts` | 默认布局、主题、页签等全局配置 |

### 3.6 layouts / locales / stores

| 文件 | 作用 |
| --- | --- |
| `layouts/basic-layout/` | 后台主框架：侧边菜单、顶栏、内容区、页脚 |
| `layouts/multi-tab/` | 多标签页容器 |
| `locales/lang/zh-CN.ts`、`en-US.ts` | 中英文文案 |
| `stores/user.ts` | 用户信息、登录态、动态路由生成 |
| `stores/app.ts` | 主题、布局、全局设置 |
| `stores/multi-tab.ts` | 页签列表与状态 |
| `stores/layout-menu.ts` | 菜单展开/选中状态 |

### 3.7 pages（页面）

| 目录 | 作用 |
| --- | --- |
| `pages/common/` | 登录、登录源页、重定向、路由出口、iframe 容器 |
| `pages/welcome/` | 登录后的首页/工作台 |
| `pages/account/` | 个人中心、个人设置 |
| `pages/blog/` | 文章（essay）、分类、标签、评论、收藏、留言、友链、相册、树洞、黑名单、站点信息 |
| `pages/system/` | 用户、角色、权限、菜单、IP、操作日志、登录日志、服务器监控 |
| `pages/data-screen/` | 数据可视化大屏 |
| `pages/exception/` | 401/403/404/500 及组件错误页 |
| `pages/comps/` | 组件示例（loading） |

### 3.8 router（路由与守卫）

| 文件 | 作用 |
| --- | --- |
| `router/static-routes.ts` | 无需权限的静态路由（登录、异常页等） |
| `router/dynamic-routes.ts` | 依赖登录后才可访问的路由 |
| `router/generate-route.ts` | 把后端菜单数据转换为 Vue Router 路由 |
| `router/router-modules.ts` | 用 `import.meta.glob` 建立「后端组件路径 → 页面文件」映射 |
| `router/router-guard.ts` | 全局前置守卫：校验 token、拉取用户信息、注入动态路由、设置标题 |
| `router/index.ts` | 创建路由实例并注册守卫 |

### 3.9 utils

| 文件 | 作用 |
| --- | --- |
| `utils/request.ts` | Axios 封装：baseURL、token 注入、loading、错误提示、401 跳转 |
| `utils/threejs.ts`、`utils/worker.ts` | STEP 模型加载、Web Worker 解析与 WebGL 资源释放 |
| `utils/CompressedImage.ts` | 上传前图片压缩 |
| `utils/tree.ts` | 菜单/分类等树形数据转换 |
| `utils/tools.ts` | 通用工具函数 |
| `utils/route-listener.ts`、`utils/page-bubble.ts` | 路由事件总线、页面气泡提示 |

---

## 4. 快速开始

### 4.1 安装与启动

```bash
pnpm install
pnpm dev        # Mist 启动，端口 6678
# 或仅用 Vite
pnpm devV
```

启动前请确保后端在 `http://127.0.0.1:8080` 运行；如需改地址，修改 `vite.config.ts` 中的 proxy。

### 4.2 构建

```bash
pnpm build          # mist build，产物在 dist
pnpm build:vercel   # Nitro 构建，用于 Vercel
pnpm preview        # 本地预览构建结果
pnpm typecheck      # 类型检查
pnpm lint           # ESLint 修复
```

### 4.3 环境变量

| 变量 | 说明 |
| --- | --- |
| `VITE_APP_BASE_API` | 接口前缀，默认 `/api` |
| `VITE_BASE_URL` | 部署子路径，默认 `/backend` |
| `VITE_APP_LOAD_ROUTE_WAY` | 路由加载方式，`BACKEND` 表示菜单由后端下发 |
| `VITE_GLOB_APP_TITLE` | 站点标题 |
| `VITE_APP_PROD` | 是否显示侧边配置按钮 |

---

## 5. 权限与动态路由

1. 登录成功后 token 写入本地存储。
2. 路由守卫发现无用户信息时，请求用户信息与菜单。
3. `generate-route.ts` 把菜单字段（path、name、component、meta）转成路由记录，组件路径交给 `router-modules.ts` 映射为真实文件。
4. `router.addRoute()` 动态注入，随后 `replace` 重新进入目标页。
5. 按钮级权限用 `v-access` 指令控制显隐，权限数据来自用户信息。

---

## 6. 部署

- **Nginx / 容器**：`pnpm build` 后把产物放到 Nginx，`default.conf` 已包含 history 模式回退配置，站点路径为 `/backend`。
- **Vercel**：`pnpm build:vercel` 使用 Nitro 输出，`vercel.json` 已配置路由。
- 部署后需保证前端访问的 `/api` 被正确反向代理到后端服务。

---

## 7. 已知限制

1. 后端目前只实现了文章、分类、标签、用户、角色、菜单、轮播图、站点信息；评论、收藏、留言、友链、相册、树洞、日志、权限、服务器监控等页面暂无对应接口。
2. 权限控制主要在前端（菜单过滤 + `v-access` 指令），后端接口未做角色/权限校验。
3. 动态路由强依赖后端菜单数据，菜单配置错误会直接导致页面 404。
4. `.env` 中的部署子路径为 `/backend`，本地使用 Vite 直接访问时需注意与 Nginx 配置一致。
