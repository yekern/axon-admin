<h1 align="center">Axon Admin</h1>

<p align="center">基于 <a href="https://github.com/yekern/axon">Axon</a> 框架的企业级管理后台 · Go + Vue 3</p>
<p align="center">A modular, production-ready admin console built with Go (Axon) and Vue 3.</p>

<p align="center">
  <a href="https://axon.esc.show"><img src="https://img.shields.io/badge/在线%20Demo-axon.esc.show-2563eb?style=for-the-badge&logo=googlechrome&logoColor=white" alt="Live Demo"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-22c55e?style=for-the-badge" alt="MIT License"></a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Axon-v0.2.11-4f46e5?style=flat-square" alt="Axon">
  <img src="https://img.shields.io/badge/Vue-3-42b883?style=flat-square&logo=vue.js&logoColor=white" alt="Vue 3">
  <img src="https://img.shields.io/badge/Vite-7-646cff?style=flat-square&logo=vite&logoColor=white" alt="Vite">
  <img src="https://img.shields.io/badge/TypeScript-5-3178c6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript">
  <img src="https://img.shields.io/badge/Element%20Plus-2-409eff?style=flat-square&logo=element&logoColor=white" alt="Element Plus">
  <img src="https://img.shields.io/badge/Docker-Compose-2496ed?style=flat-square&logo=docker&logoColor=white" alt="Docker">
</p>

<p align="center">
  <a href="https://axon.esc.show">🌐 在线体验</a> ·
  <a href="#-快速开始">🚀 快速开始</a> ·
  <a href="#-界面预览">📸 界面预览</a> ·
  <a href="#-系统架构">🏗 系统架构</a> ·
  <a href="#-docker-部署">🐳 Docker 部署</a> ·
  <a href="docs/README.md">📚 项目文档</a>
</p>

---

## 项目简介

**Axon Admin** 是一个开箱即用的中后台管理系统，后端基于自研 Go 框架 [Axon](https://github.com/yekern/axon)，前端采用 Vue 3 + TypeScript + Element Plus。

项目以「**可扩展的业务底座**」为目标：认证、RBAC、动态菜单、审计、附件存储、监控、定时任务、通知、邮件/短信、OAuth/支付渠道配置等常见后台能力均已实现，并提供完整的 Service 分层、类型化响应、Playwright E2E 以及 Docker Compose 部署编排。

### 为什么选择 Axon Admin

- **完整的管理后台闭环**：不是空壳模板，认证、权限、用户/角色/组织、菜单、字典、站点设置、附件、存储渠道、通知、审计、监控、定时任务、邮件/短信、OAuth/支付渠道均已落地。
- **安全默认（Secure by Default）**：JWT 刷新轮换、单点会话、登录失败锁定、图形验证码、TOTP 两步验证与恢复码、受信设备、审计脱敏、敏感配置加密与掩码、附件私有访问控制、`SafeURL` 出站防护、文件响应 CSP。
- **清晰的分层架构**：`handlers` 只做 HTTP 适配，`services/<domain>` 承载业务逻辑，模型与仓储跨端共享；同域内按职责拆分文件并统一 `types.go`。
- **前后端契约统一**：Axon 标准信封 `{code,message,data,request_id}` + 框架分页 `database.Query` / `database.ListResult[T]`，前端自动适配；响应数据全部类型化，不返回裸 `map[string]any`。
- **工程化配套**：单一命令完成构建/测试/类型检查/E2E，`Makefile`、多阶段 `Dockerfile`、`docker-compose.yml`，支持交叉编译与版本注入。

> 🌐 在线 Demo：<https://axon.esc.show>
> 演示环境数据可能不定期重置，账号/验证码/安全策略以演示站页面为准。
>
> 当前 `demo` 分支已内置演示模式：开启 `DEMO_ENABLED=true` 后，登录页会展示示例账号并支持一键填入，`seed --only demo` 会生成示例组织/用户/字典/通知数据；详见 [`docs/architecture/demo-environment.md`](docs/architecture/demo-environment.md)。

## 界面预览

### 工作台总览

![工作台总览](docs/assets/screenshots/dashboard.png)

### 登录 / 菜单 / 角色 / 监控 / 站点设置

| 登录页 | 菜单管理 |
| :---: | :---: |
| <img src="docs/assets/screenshots/login.png" alt="登录页" width="100%"> | <img src="docs/assets/screenshots/menu.png" alt="菜单管理" width="100%"> |
| **角色管理** | **系统监控** |
| <img src="docs/assets/screenshots/role.png" alt="角色管理" width="100%"> | <img src="docs/assets/screenshots/monitor.png" alt="运行信息" width="100%"> |

<p align="center">
  <img src="docs/assets/screenshots/site-settings.png" alt="站点设置" width="720">
</p>

## ✨ 功能特性

### 🔐 认证与安全

- 用户名密码登录、图形验证码、失败次数锁定（15 分钟）
- JWT access/refresh 双令牌、刷新轮换、单点会话、管理员强制下线
- 独立 `admin` JWT guard，支持 `/auth/2fa/*` 两步验证挑战流程
- TOTP 2FA：绑定/激活、一次性恢复码、关闭/重生成、错误次数限制
- 受信设备（HttpOnly Cookie）、强制绑定 2FA 安全策略
- 个人中心：头像、昵称、邮箱、手机号、修改密码、密码策略校验
- 审计日志脱敏（请求体/响应体/查询串/嵌套 JSON）、登录日志独立视图

### 👥 用户与权限体系

- 用户管理：多部门/多岗位/多角色、有效期、启停、导出
- 角色管理：菜单/按钮权限分配、数据范围、内置超管保护
- 组织架构树、岗位管理、临时权限（带有效期）
- 动态菜单：目录/菜单/按钮三种类型、多语言标题、缓存与权限失效
- 防越权：非超管不可授予/操作超管、临时权限不能超出自身权限

### ⚙️ 配置与内容管理

- 数据字典：类型/条目 CRUD、xlsx 模板下载与批量导入（行级错误）
- 站点设置：品牌名称/主题包/Logo、安全策略、存储策略（密钥加密脱敏）
- 客户端配置：按 key 管理、敏感键保护、下发开关
- 菜单与权限码支持中/英/韩多语言，界面支持 `zh/en/ko` 实时切换

### 📦 附件与存储

- 文件上传、分片上传/合并/中止、秒传（归属校验）、回收站/恢复/彻底删除
- 图片缩略图/预览图生成、图片像素上限保护
- 公开访问 `/storage/:id/:name` 与签名私有访问 `/files/:id`
- 存储渠道：本地/Qiniu/OSS/COS/MinIO，密钥加密、默认渠道、连接测试
- 上传策略、文件类型校验魔数、配额与大小限制

### 📊 运维监控与审计

- 运行信息：主机/进程 CPU、内存、磁盘、Go Runtime、Goroutines、DB/Redis 状态
- 实时趋势与请求指标（QPS、5xx 率、P50/P95/P99、延迟/流量）
- Redis 缓存浏览/删除、MySQL 慢查询（条件触发）
- 系统日志：日志文件列表、尾部查看、级别/关键字过滤、下载
- 操作审计/登录审计：筛选、详情、xlsx 导出

### 📨 通知 / 任务 / 渠道

- 站内通知广播、已读状态、未读数、幂等发布
- 告警外发：Webhook（HMAC 签名）与邮件
- 动态定时任务：cron 表达式、HTTP 任务与内置系统动作、执行日志
- 消息队列消费者（`worker`）与内置清理任务
- 邮件渠道/模板/预览/测试发送/日志；短信渠道/模板/测试发送/日志
- 三方登录渠道与支付渠道配置、密钥脱敏、配置自检

## 🏗 系统架构

```mermaid
flowchart LR
    U[Vue 3 管理后台] -->|REST / Bearer JWT| G[Axon HTTP Server]
    G --> MW[认证 / RBAC / 审计 / 指标中间件]
    MW --> H[Handlers · 管理端]
    H --> S[Services · 业务域]
    S --> R[Repositories / GORM]
    S --> C[(Redis · 缓存/队列/锁)]
    S --> F[(本地 / 对象存储)]
    R --> DB[(MySQL / PostgreSQL / SQLite)]
    S --> N[邮件 / 短信 / 通知 / 定时任务 / 队列]
```

### 技术栈

| 图层 | 技术 |
|---|---|
| 后端框架 | Go 1.27 · [Axon v0.2.11](https://github.com/yekern/axon) · Gin |
| 数据访问 | GORM · MySQL 8 / PostgreSQL / SQLite(CGO) |
| 缓存/队列 | Redis 7 · Axon Cache/Queue/Lock |
| 认证安全 | JWT · RBAC · TOTP · Captcha · CSRF 防护 |
| 前端 | Vue 3 · TypeScript · Vite · Element Plus · Pinia · Vue Router · vue-i18n · ECharts |
| 工程化 | Makefile · axon build · Playwright E2E · 多阶段 Dockerfile · Docker Compose |

### 目录结构

```text
.
├── app/                    # 装配与接线：providers/、routes/、middleware/、console/
├── config/                 # 业务类型化配置段（结构体/默认值/校验/注册）
├── internal/
│   ├── models/             # 共享 GORM 模型
│   ├── repositories/       # 共享数据访问层
│   ├── services/<domain>/  # 业务域 service（types.go + 子域文件）
│   ├── handlers/admin/     # 管理端 HTTP handler（同端单包）
│   ├── requests/admin/     # 请求 DTO 与校验
│   ├── shared/             # 共享错误、分页、响应、导出工具
│   ├── observability/      # 指标与可观测性
│   └── events/ listeners/ jobs/ tasks/ policies/
├── database/
│   ├── migrations/         # goose SQL 迁移（Up/Down）
│   ├── factories/ seeders/
├── resources/apps/manager/ # Vue 3 管理后台源码（含 e2e/）
├── locales/                # i18n 文案
├── public/                 # 静态资源（public/manager 为构建产物）
├── deploy/                 # 容器配置与 entrypoint
├── docs/                   # 架构、功能设计、验收文档
├── config.toml             # 配置键与默认值（支持 ${VAR:-default} 环境占位符）
├── Makefile                # 开发/测试/构建/部署命令
├── Dockerfile
├── docker-compose.yml
└── main.go
```

## 🚀 快速开始

### 环境要求

- Go 1.27+
- Node.js 22+ / pnpm 10+
- MySQL 8.x（默认）/ Redis 7.x
- 可选：Docker + Docker Compose（一键部署）

### 本地启动

```bash
# 1. 配置环境变量（.env 已在 .gitignore 中）
cp .env.example .env
go run . key:generate
# key:generate 输出 APP_KEY 与 JWT_SECRET；再为后台 guard 设置 ADMIN_JWT_SECRET（>= 32 字节）
# config.toml 内置本地开发默认值（MySQL/Redis/端口等），日常开发只需按需在 .env 覆盖

# 2. 执行迁移与种子
go run . migrate
go run . seed

# 3. 安装前端依赖并构建管理后台
pnpm install
pnpm -F manager build

# 4. 启动服务
go run . serve
```

访问：

- 管理后台：<http://127.0.0.1:28080/manager/>
- 管理 API：`/admin/api`
- 健康检查：`/healthz`、`/readyz`

默认管理员账号：`admin` / `admin123456`（可用 `AXON_ADMIN_INITIAL_PASSWORD` 覆盖，首次登录后请立即修改密码）。

本地前端开发：

```bash
pnpm -F manager dev     # Vite 开发服务，/admin 代理到 http://localhost:28080
```

### 配置方式

Axon v0.2.11 采用 **TOML 定义键与默认值 + 环境变量提供环境相关值** 的统一配置模型：

- `config.toml` 字符串值支持 `${VAR:-default}`（未设置或为空时使用默认值）与 `${VAR}`（无默认值必填占位符），如 `host = "${DB_HOST:-127.0.0.1}"`、`key = "${APP_KEY}"`。
- `.env.example` 列出推荐短名（`APP_KEY`、`JWT_SECRET`、`ADMIN_JWT_SECRET`、`DB_HOST`、`DB_PASSWORD`、`REDIS_ADDR`、`LOG_LEVEL` 等）；`.env` 自动加载且不入库，**进程环境变量优先于 `.env`，`.env` 优先于 `config.toml`**。
- 未写占位符的键仍可用 `AXON_<PATH>` 覆盖（如 `AXON_SERVER_READ_TIMEOUT=10`）；额外数据库连接、存储盘、JWT guard 等动态项需先在 `config.toml` 声明表和目标字段。
- 业务类型化配置段（`config/*.go`）优先级：代码默认 < `config.toml [section]` < 同目录 `<section>.toml` / `config/<section>.toml` < 环境变量（占位符或 `AXON_<SECTION>_<FIELD>`，字面值） < 运行时 `Section.SetTemp` > `Section.Set`。Section 的 map 字段不能通过 `AXON_*` 覆盖，需使用 TOML 或运行时设置。
- 修改 `.env`/`config.toml` 后需重启服务；`config.toml` 变更或 `app.env=production` 请使用 `--config` 指定部署配置。

## 🧪 测试与检查

```bash
make check              # go build + go test + 前端 typecheck
make test               # Go 单元测试
pnpm -F manager typecheck
pnpm -F manager build
make test-e2e           # Playwright E2E（需服务已启动并托管最新 public/manager）
```

- 业务域全覆盖：21 个 service 包均有单元测试。
- E2E 用例（`resources/apps/manager/e2e/`）覆盖登录/错误凭证、语言与菜单切换、弱密码表单保留、监控 CPU 与系统日志。
- 修改迁移后在干净数据库执行 `go run . migrate && go run . seed` 验证。
- 路由与权限清单：`go run . routes:list`；OpenAPI 生成：`go run . docs:generate --out docs/openapi.json`。

## 🐳 Docker 部署

```bash
# 确保 .env 已配置 APP_KEY / JWT_SECRET / ADMIN_JWT_SECRET
make docker-config      # 校验 compose 配置
make docker-up          # 构建并启动 app + mysql + redis（启动时自动 migrate）
make docker-seed        # 首次初始化管理员/菜单数据
make docker-logs        # 查看 app 日志
make docker-down        # 停止容器（保留数据卷）
```

- 多阶段构建：Node 构建管理后台 → Go 静态二进制（`CGO_ENABLED=0`）→ Alpine 非 root 运行；`/app/storage` 持久化数据卷。
- 容器配置 `deploy/config.docker.toml`，MySQL/Redis 指向 compose 内部服务，密钥由环境变量注入；默认不向宿主机暴露数据库/Redis 端口。
- Compose 默认 `DOCKER_APP_ENV=local` 便于本地冒烟，端口 `28080:28080`（可用 `APP_PORT=28081 make docker-up`）。
- 生产部署：设置 `DOCKER_APP_ENV=production`，配置真实 SMS/SMTP 驱动（`SMS_DRIVER`、`MAIL_DRIVER` 或 `AXON_SMS_DRIVER`、`AXON_MAIL_DRIVER`）、强数据库密码（`DB_PASSWORD`、`MYSQL_ROOT_PASSWORD`）、HTTPS 与 `COOKIE_SECURE=true` / `SESSION_SECURE=true`。
- 镜像默认不包含 SQLite/CGO（适合 MySQL/PostgreSQL）；SQLite 本地可使用 `axon build --cgo`。

### 构建命令

```bash
axon build --version 0.1.0       # 当前平台二进制 -> dist/axon-admin
axon build --targets linux/amd64,darwin/arm64
axon build --cgo                 # 启用 CGO（SQLite）
```

> Axon v0.2.10 起 `--version` 会校验 `main.go` 中的可注入 `var version` 是否声明并被使用；缺失或未使用将直接报错，避免静默忽略版本号。

## 🧩 扩展开发约定

- 路由在 `app/routes/` 按端注册；Provider、命令、中间件分别在 `app/providers.go`、`app/console/`、`app/middleware.go` 接入。
- 业务逻辑放 `internal/services/<domain>/`：参数/返回/查询结构体放同包 `types.go`，不跨包搬移；新增复杂域按子职责拆文件。
- 分页统一使用 `database.Query` / `*database.ListResult[T]`，handler 使用 `c.Success(res.Items, c.Paginate(...))`。
- 响应 `data` 使用类型化结构（公共 `response.IDResult`），禁止 `map[string]any` 作为响应数据。
- 配置优先级：代码默认 < `config.toml`/`[section]` < `<section>.toml` < 环境变量（`${VAR}` 占位符 / `AXON_*` 覆盖） < 运行时 Section 覆盖；密钥只放 `.env`/环境变量。
- 生产环境禁止 `AutoMigrate`：模型变更必须写 `database/migrations/*.sql`。

框架 CLI 代码生成：

```bash
axon make service email/Email
axon make handler admin/User
axon make request admin/User
axon make provider providers/Admin
axon make middleware middleware/Obs
axon make migration add_user_field
```

更多命名与目录规范见 [`docs/architecture/project-structure.md`](docs/architecture/project-structure.md)。

## 📚 文档

- 文档总索引：[`docs/README.md`](docs/README.md)
- 管理后台需求/设计/验收（S1-S9 + 2FA + 安全审查）：[`docs/product/admin-backend-integration.md`](docs/product/admin-backend-integration.md)
- 前端接口与契约分析：[`docs/architecture/admin-frontend-api-analysis.md`](docs/architecture/admin-frontend-api-analysis.md)
- 多端目录与分层约定：[`docs/architecture/project-structure.md`](docs/architecture/project-structure.md)
- Axon 框架文档：<https://github.com/yekern/axon>（`docs/manual/`、`docs/architecture/`）

## 🤝 贡献与反馈

欢迎提交 Issue / Pull Request 改进 Axon Admin。提交前请确保：

```bash
make check
pnpm -F manager build
make test-e2e
```

- 安全问题请勿公开提交包含敏感信息的复现步骤，可先通过仓库维护者联系。
- 代码与文档遵循单一事实源：同一事实只在文档中维护一处，其余链接引用。

## 📄 License

本项目基于 [MIT License](LICENSE) 开源。
