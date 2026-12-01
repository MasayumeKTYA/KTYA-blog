# KTYA 博客前台

面向访客的博客展示站，基于 Vue 3 + Element Plus，配套 [go-backend](../go-backend) 使用，提供文章阅读、归档浏览、登录注册和个性化视觉交互。

- 开发端口：`99`，接口代理 `/api` → `http://127.0.0.1:8080`
- 部署子路径：`/zy`

---

## 1. 主要功能

- **首页**：Banner 轮播、品牌区、图片区、文章卡片流
- **文章**：详情渲染（Markdown）、顶部目录、移动端目录、上下篇、浏览量上报
- **归档**：时间轴、分类文章列表、标签文章列表
- **用户**：登录、注册、重置密码、个人设置
- **站点配置**：站点信息、背景图、头像由接口下发
- **视觉交互**：明暗主题切换、音乐播放器、鼠标拖尾、粒子背景、文字故障效果、滚动视差、电子时钟、阅读模式
- **体验增强**：图片懒加载、滚动入场动画、回到顶部、全屏、搜索、开发工具拦截

> 说明：相册、友链、音乐、关于、树洞、留言等页面文件仍然保留，但对应路由已在 `src/router/routers.ts` 中注释，当前线上只启用首页、归档、文章、登录注册和设置。

---

## 2. 技术栈

| 类别 | 技术 |
| --- | --- |
| 框架 | Vue 3.3 + TypeScript |
| 构建 | Vite 4 |
| UI | Element Plus |
| 样式 | Tailwind CSS + SCSS |
| 状态 | Pinia |
| 路由 | Vue Router 4 |
| 请求 | Axios |
| 动画 | GSAP、Swiper、vue3-danmaku |
| 3D | Three.js + occt-import-js（Web Worker 解析 STEP） |
| 图表 | ECharts |
| 编辑器 | md-editor-v3 |

---

## 3. 目录与文件说明

```text
KTYA-front-blog/
├── index.html
├── vite.config.ts           # 端口 99、/api 与 /wapi 代理、gzip、自动导入、SVG 图标、体积分析
├── tailwind.config.js       # Tailwind 配置
├── postcss.config.js
├── tsconfig.json / tsconfig.node.json
├── Dockerfile / default.conf# 容器与 Nginx 配置
├── .env / .env.development / .env.production
└── src/
```

### 3.1 入口与全局

| 文件 | 作用 |
| --- | --- |
| `src/main.ts` | 应用入口：注册路由、Pinia、全局组件、全局指令与样式 |
| `src/App.vue` | 根组件 |
| `src/styles/` | 全局 SCSS、Tailwind、变量与主题样式 |
| `src/types/` | 自动导入与组件类型声明、occt-import-js 类型补丁 |

### 3.2 apis（请求封装）

| 目录 | 作用 |
| --- | --- |
| `apis/article/` | 文章列表、详情、搜索、归档、相关推荐、浏览量 |
| `apis/category/`、`apis/tag/` | 分类、标签数据 |
| `apis/user/`、`apis/email/` | 登录注册、用户信息、邮箱验证码 |
| `apis/home/`、`apis/website/` | 首页聚合数据、站点配置 |
| `apis/music/`、`apis/thirdParty/` | 音乐接口、第三方接口 |
| `apis/favorite/`、`apis/like/` | 收藏、点赞 |
| `apis/photo/`、`apis/link/`、`apis/leaveWord/`、`apis/treeHole/` | 相册、友链、留言、树洞（后端暂未实现） |

### 3.3 components（页面级与视觉组件）

| 组件 | 作用 |
| --- | --- |
| `Layout/` | 前台整体布局：头部、内容区、页脚 |
| `Banner/` | 首页轮播 |
| `Card/`、`CardEssay/`、`CardInfo/` | 文章卡片、随笔卡片、信息卡片 |
| `Comment/` | 评论区（含子评论、表情选择、回复框），依赖评论接口 |
| `Pagination/`、`Search/`、`ToTop/`、`GoBottom/` | 分页、搜索、回到顶部/底部 |
| `DayNightToggle/`、`ReadingMode/`、`Fullscreen/` | 主题切换、阅读模式、全屏 |
| `Music/`、`Particles/`、`MouseTrail/`、`TextGlitch/`、`ScrollParallax/`、`Wave/`、`ElectronicClocks/` | 音乐播放与视觉特效 |
| `Loading/`、`SvgIcon/`、`ContextMenu/`、`DevToolsBlocker/` | 加载态、图标、右键菜单、开发者工具拦截 |
| `components/index.ts` | 全局组件批量注册 |

### 3.4 其他目录

| 目录/文件 | 作用 |
| --- | --- |
| `router/index.ts` | 创建路由实例 |
| `router/routers.ts` | 路由表；未启用页面的路由以注释保留 |
| `store/modules/user.ts` | 用户信息与登录态 |
| `store/modules/website.ts` | 站点信息 |
| `store/modules/music.ts` | 播放器状态 |
| `store/modules/pagination.ts` | 分页状态 |
| `store/modules/loading.ts` | 全局加载状态 |
| `config/config.ts` | 站点级配置（标题、背景、社交链接等） |
| `const/Jwt/`、`const/Visits/` | token 相关常量、访问统计常量 |
| `directives/vLazy.ts` | 图片懒加载 |
| `directives/vSlideIn.ts` | 滚动进入视口动画 |
| `directives/vViewRequest.ts` | 元素曝光后上报浏览 |
| `utils/http.ts` | Axios 实例：baseURL、token、统一异常处理 |
| `utils/threejs.ts`、`utils/worker.ts` | STEP 模型解析、缓存、并发去重与 WebGL 资源释放 |
| `utils/auth.ts`、`utils/tool.ts`、`utils/transform.ts` | token 存取、通用工具、数据转换 |
| `utils/O.o/` | 表情数据与解析 |
| `utils/base64-img/` | 图片占位与 Base64 处理 |

### 3.5 views（页面）

| 页面 | 作用 |
| --- | --- |
| `Home/` | 首页，由 Brand、Images、Main 三块组成 |
| `Article/` | 文章详情，含桌面端与移动端目录 |
| `Pigeonhole/TimeLine/` | 时间轴归档 |
| `Pigeonhole/Category/` | 分类文章 |
| `Pigeonhole/Tags/` | 标签文章 |
| `Pigeonhole/ArticleList/` | 归档通用文章列表 |
| `Welcome/` | 登录、注册、重置密码 |
| `Setting/` | 用户设置 |
| `Layout/` | 布局壳 |
| `About/`、`Link/`、`Music/`、`Photo/`、`Amusement/` | 关于、友链、音乐、相册、树洞与留言（路由未启用） |

---

## 4. 快速开始

```bash
pnpm install
pnpm dev      # Vite，端口 99
pnpm build    # 生产构建，产物在 dist
pnpm preview  # 预览构建结果
```

启动前确保后端在 `http://127.0.0.1:8080`。代理地址写在 `vite.config.ts` 的 `server.proxy` 中，`.env` 里的 `VITE_SERVE` 当前未被读取，改后端地址请直接改 `vite.config.ts`。

### 环境变量

| 变量 | 说明 |
| --- | --- |
| `VITE_BASE_URL` | 部署子路径，默认 `/zy` |
| `VITE_APP_BASE_API` | 博客接口前缀，默认 `/api` |
| `VITE_MUSIC_BASE_API` | 音乐接口前缀，默认 `/wapi` |
| `VITE_FRONTEND_URL` | 前台访问域名，用于生成分享/跳转链接 |
| `VITE_ENABLE_DEV_TOOLSBLOCKER` | 是否禁用开发者工具 |
| `VITE_YIYAN_API` | 自定义「一言」接口，留空用官方接口 |

---

## 5. 3D STEP 预览

文章详情支持展示 STEP 模型：

1. 通过接口获取 STEP 文件地址；
2. 在 Web Worker 中调用 `occt-import-js` 解析为网格数据，避免阻塞主线程；
3. 主线程用 Three.js 渲染，并对相同文件做缓存与并发去重；
4. 组件卸载时释放几何体、材质、纹理与渲染器，防止 WebGL 内存泄漏。

---

## 6. 部署

- **Nginx / 容器**：`pnpm build` 后部署 `dist`，`default.conf` 已配置 history 回退；站点路径 `/zy`。
- **接口代理**：生产环境需把 `/api`（以及需要时的 `/wapi`）反代到后端，不能依赖 Vite dev server。

---

## 7. 已知限制

1. 多数页面（关于、友链、音乐、相册、树洞、留言）路由被注释，实际只启用首页、归档、文章、登录注册与设置。
2. 评论、点赞、收藏、留言、树洞、相册、友链、音乐等接口在后端未实现，相关组件只能展示或会请求失败。
3. `.env` 与 `vite.config.ts` 的代理配置不一致（env 写 8088，vite 固定 8080），联调时以 `vite.config.ts` 为准。
4. 播放器、弹幕、鼠标特效等视觉组件依赖第三方服务或本地资源，部署时需确认静态资源路径。
