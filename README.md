# axon-admin

基于 [Axon](https://github.com/yekern/axon) v0.2.4 的业务项目：后端管理接口 + 管理后台前端（`resources/apps/manager`，构建产物在 `public/manager/`）。

## 快速开始

```bash
go mod tidy
go run . migrate        # 执行 database/migrations/（MySQL 连接见 config.toml）
go run . seed           # 初始化超管 admin（密码 admin123456，可用 AXON_ADMIN_INITIAL_PASSWORD 覆盖）与菜单
go run . serve          # 启动 HTTP 服务（默认 :28080，需要 Redis 与 MySQL 可连接）
pnpm install && pnpm build:manager   # 构建管理后台到 public/manager/
```

- 管理后台：`http://127.0.0.1:28080/manager/`（初始账号 `admin` / `admin123456`，登录后请立即改密）
- 管理接口前缀：`/admin/api`（认证使用独立 `admin` JWT guard，密钥 `AXON_JWT_GUARDS_ADMIN_SECRET` 在 `.env`）
- 健康检查（由框架 bootstrap 自动注册）：`GET /healthz`（存活）、`GET /readyz`（就绪）

> 完整启动需要 Redis（默认 `127.0.0.1:6379`）；`migrate`、`migrate:status`、`routes:list`、`seed` 使用最小 boot profile，不依赖 Redis。可在 `config.toml` 通过 `[redis] enabled=false`、`[jwt] enabled=false`、`[i18n] enabled=false`、`[ws] enabled=false`、`[queue] enabled=false` 关闭未用能力。

## 常用命令

| 命令 | 说明 |
|---|---|
| `go run . serve` | 启动 HTTP 服务、静态资源、cron 定时任务 |
| `go run . migrate` / `migrate:status` / `migrate:rollback` / `migrate:fresh` | 数据库迁移（goose 单文件 Up/Down） |
| `go run . routes:list` | 列出路由/权限/命名路由 |
| `go run . docs:generate --out docs/openapi.json` | 根据路由文档元数据与 DTO 生成 OpenAPI 3.0 JSON |
| `go run . worker` | 运行异步消费者（事件队列桥、异步通知、注册的 job） |
| `go run . seed --only <name>` | 运行数据库填充器 |
| `go run . token:issue <user-id> [--tenant t1] [--roles admin,user]` | 签发默认 guard 的演示 JWT（production 需 `--force`） |
| `go run . key:generate` | 输出 `.env` 兼容的 `AXON_APP_KEY` 与 `AXON_JWT_GUARDS_DEFAULT_SECRET` |
| `axon make <kind> <Name>` | 生成业务文件（见下表） |

## 目录结构

- `app/`: 组合与接线（`providers.go` 汇总 providerList 与 Commands，`providers/provider_*.go` 按领域装配 App/Route/Event/Cron，`routes/` 路由入口，`middleware/` 业务中间件包、`middleware.go` 注册 `Middleware()`，`console/` CLI 命令，`configure.go`/`drivers.go` 扩展点）
- `config/`: 业务类型化配置段（结构体 + 默认值 + 校验 + `init()` 注册；`main.go` 传 `config.Sections()`）
- `internal/`: `models/`、`repositories/` 为跨端共享数据层；业务服务按域共享于 `services/<domain>/`；HTTP 入口与 DTO 按端分目录、同包按域拆文件（`handlers/<port>/*_handler.go`、`requests/<port>/*_request.go`，如 `handlers/admin/auth_handler.go`；后续 `member`、`agent`、`merchant` 同构）；`shared/` 放跨域共享错误/工具；`events`/`listeners`/`jobs`/`tasks`/`policies` 为框架注册表目录。详见 `docs/architecture/project-structure.md`
- `database/`: `factories/`、`seeders/` 包内收集器（`AppServiceProvider` 通过 `Bind(app)` 显式装配）
- `database/migrations/`: goose 迁移文件
- `locales/`: i18n 语言包（校验消息）
- `public/`: 静态资源
- `config.toml`: 全量配置参考；`.env` 保存本机密钥（gitignored）

## 路由与装配约定

- 路由表在 `app/routes/`（每端一个文件，如 `admin.go`）；无需 Application 依赖的路由由 `routes.Register(r)` 统一注册，需要从 Application 构造 service/handler 的端路由由 `app/providers/provider_<port>.go` 注入后调用该端的注册函数。API 路由补充 `.Summary/.Tags/.Query/.Request/.Response/.Auth/.Perm` 元数据以生成 OpenAPI。
- Provider 在 `app/providers.go` 的 `providerList(...)` 注册；中间件在 `app/middleware.go` 的 `Middleware()` 列表注册；业务命令在 `app/console/` 并通过 `app.Commands` 暴露。
- `internal/{events,listeners,jobs,tasks}` 通过包内注册表 + 对应 Provider 显式绑定；`internal/policies`、`database/{factories,seeders}` 通过包内收集 + `AppServiceProvider.Register` 显式 `Bind(app)` 到 Application-scoped registry。
- 生产环境禁止 `AutoMigrate`：模型变更写 `database/migrations/*.sql`（goose Up/Down）并运行 `go run . migrate`。
- 配置优先级：代码默认 < `config.toml [section]` < `<section>.toml` < `AXON_<SECTION>_<FIELD>` < 运行时 `Section.Set/SetTemp`；密钥放 `.env`/环境变量。

## 代码生成（`axon make`）

| 命令 | 生成位置 |
|---|---|
| `axon make model User --fields "name:string email:string"` | `internal/models/user.go` |
| `axon make repository User` | `internal/repositories/user.go` |
| `axon make handler User` | `internal/handlers/user.go` |
| `axon make test User` | `internal/handlers/user_test.go` |
| `axon make service User` | `internal/services/user.go` |
| `axon make request CreateUser --fields "name:string"` | `internal/requests/create_user.go`（多端项目：service 归入 `internal/services/<domain>/`，handler/request 归入 `internal/{handlers,requests}/<port>/<domain>_{handler,request}.go`，同端共用包） |
| `axon make event OrderPaid --fields "order_id:string amount:int"` | `internal/events/order_paid.go` |
| `axon make listener OrderPaid` | `internal/listeners/order_paid.go` |
| `axon make job SendMail` | `internal/jobs/send_mail.go` |
| `axon make notification OrderPaid` | `internal/notifications/order_paid.go` |
| `axon make policy Post` | `internal/policies/post.go` |
| `axon make task Cleanup` | `internal/tasks/cleanup.go` |
| `axon make provider providers/User` | `app/providers/provider_user.go` |
| `axon make command Sync` | `app/console/sync.go` |
| `axon make middleware middleware/Auth` | `app/middleware/middleware_auth.go` |
| `axon make migration create_users` | `database/migrations/<ts>_create_users.sql` |
| `axon make factory User` | `database/factories/user.go` |
| `axon make seeder User` | `database/seeders/user.go` |

## 修改后验证

```bash
go build ./...
go test ./...
```

涉及路由/HTTP 时运行 `go run . routes:list`，必要时 `go run . serve` 后验证 `/healthz`、`/readyz`；改动迁移时在干净库上验证 `go run . migrate`。
前端改动需运行 `pnpm -F manager typecheck && pnpm -F manager build`；E2E 用例见 `resources/apps/manager/e2e/`，在服务已启动并托管 `public/manager` 后运行 `pnpm -F manager e2e`（可用 `E2E_BASE_URL` 覆盖地址，默认 `http://127.0.0.1:28080`）。

打包使用框架 CLI：`axon build` 默认以 `CGO_ENABLED=0` 构建当前平台并输出到 `dist/axon-admin`；交叉编译用 `axon build --targets linux/amd64,darwin/arm64`；需要 SQLite/CGO 时加 `--cgo`；版本注入用 `axon build --version 1.2.3`（`main.version`）。

## Makefile 与 Docker 部署

常用命令：

```bash
make help          # 查看全部命令
make check         # go build + go test + 前端 typecheck
make test          # Go 单元测试
make build-all     # 构建管理后台 + axon build 后端二进制
make build-linux   # 交叉编译 linux/amd64
make test-e2e      # 运行 Playwright E2E（需服务已启动）
make migrate       # 本地迁移
```

Docker / Compose：

```bash
cp .env.example .env    # 已存在 .env 可跳过; 确保 AXON_APP_KEY 与两组 JWT secret 已配置
go run . key:generate   # 生成缺失的密钥行
make docker-config      # 校验 compose 配置
make docker-up          # 构建并启动 app + mysql + redis; app 启动时自动执行 migrate
make docker-seed        # 首次初始化管理员/菜单等种子数据
make docker-logs        # 查看 app 日志
make docker-down        # 停止容器（保留数据卷）
```

- 默认使用 `deploy/config.docker.toml`（容器内 `/app/config.toml`），数据库指向 compose 的 `mysql`、Redis 指向 `redis`；`MYSQL_*` 与 `AXON_*` 密钥由根目录 `.env`/环境变量注入。
- Compose 默认 `DOCKER_APP_ENV=local` 方便本地冒烟；生产部署设置 `DOCKER_APP_ENV=production`，并按框架生产校验配置真实 SMS/SMTP 驱动（`AXON_SMS_DRIVER`、`AXON_MAIL_DRIVER` 等）与 HTTPS/secure cookie。端口默认映射 `28080:28080`，本地冒烟可 `APP_PORT=28081 make docker-up`。
- 镜像为多阶段构建：Node 构建管理后台 → Go 纯静态构建后端（`CGO_ENABLED=0`，MySQL/PostgreSQL 适用；SQLite 请本地 `axon build --cgo`）→ Alpine 非 root 运行；`/app/storage` 挂载数据卷。
- MySQL/Redis 默认不暴露宿主机端口，仅在 compose 内部网络访问；生产部署请修改 `MYSQL_PASSWORD`/`MYSQL_ROOT_PASSWORD`，按需启用 Redis 认证/HTTPS（`AXON_COOKIE_SECURE=true`）。

项目文档（前端接口分析、功能需求/设计/验收）见 [`docs/README.md`](docs/README.md)；管理后台对接的当前切片与后续计划见 [`docs/product/admin-backend-integration.md`](docs/product/admin-backend-integration.md)。

框架文档见 `github.com/yekern/axon` 的 `docs/manual/` 与 `docs/architecture/`。

## 开源协议

本项目采用 [MIT License](LICENSE) 开源协议。
