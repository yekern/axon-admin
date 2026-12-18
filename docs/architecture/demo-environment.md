> 状态：已实现｜日期：2026-12-18
> 关联代码：`config/demo.go`、`database/seeders/demo.go`、`internal/services/site/service.go`、`resources/apps/manager/src/views/login/components/LoginFormPanel.vue`
> 契约：`config.toml` 的 `[demo]`；`.env.example` 的 `DEMO_*`
> 取代：无｜被取代：无

# 演示环境（demo 分支）

演示环境以**同一仓库的 `demo` 分支**维护，`main` 保持生产基线；部署 Demo 站（`axon.esc.show`）时从 `demo` 分支构建，框架升级通过 merge `main` 同步。

## 开关与配置

`config/demo.go` 注册类型化 Section `demo`（默认关闭；代码默认值 < `config.toml [demo]` < 环境变量 < 运行时覆盖）：

```toml
[demo]
enabled = "${DEMO_ENABLED:-false}"
username = "${DEMO_USERNAME:-demo}"
password = "${DEMO_PASSWORD:-Demo@123456}"
```

- `DEMO_ENABLED=true`：开启演示模式
- `DEMO_USERNAME` / `DEMO_PASSWORD`：登录页展示的示例账号密码（开启时必填，密码 8-72 字节）
- `.env.example`、`docker-compose.yml` 与容器配置 `deploy/config.docker.toml` 在 `demo` 分支默认开启（`DEMO_ENABLED=true` / `demo` / `Demo@123456`）；本地 `config.toml` 与代码默认仍为 `false`，可显式设置 `DEMO_ENABLED=false` 关闭

开启后：

1. `GET /admin/api/brand`（公开）额外返回 `demo_enabled` / `demo_username` / `demo_password`，未开启时不返回凭据。
2. 登录页在密码步骤展示「演示环境体验账号」卡片，包含账号/密码与「一键填入」按钮；文案支持中/英/韩。

## 示例数据

`database/seeders/demo.go` 注册 seeder `demo`，仅在 `demo.enabled=true` 时执行，可重复运行（幂等）：

- 部门：技术研发中心（平台研发部、应用研发部）、运营中心（内容运营部、用户运营部）
- 岗位：后端工程师、前端工程师、产品经理、运营专员
- 角色：
  - `demo_manager`（演示管理员）：全部门控菜单/按钮
  - `demo_operator`（演示运营）：页面菜单 + 字典/通知操作按钮
  - `demo_viewer`（演示只读）：全部目录与页面（无操作按钮）
- 账号（密码均为配置的 `DEMO_PASSWORD`，默认 `Demo@123456`）：
  - `demo`：演示管理员（登录页默认展示账号）
  - `operator`：演示运营
  - `viewer`：演示只读
  - `zhangsan` / `lisi`：只读示例用户，分配到不同部门和岗位
- 字典：`notice_type`、`order_status`、`priority`（含 en/ko 翻译）
- 站内通知：欢迎公告、演示数据初始化、系统维护提醒

首次初始化可直接执行 `seed --only demo`；若数据库还没有基础菜单，Seeder 会自动先执行 `AdminSeeder`。

## 本地运行

```bash
cp .env.example .env
go run . key:generate          # 写入 APP_KEY / JWT_SECRET；再手动配置 ADMIN_JWT_SECRET
go run . migrate
go run . seed --only demo      # 或 go run . seed
go run . serve                 # http://127.0.0.1:28080/manager/
```

演示登录页应展示 `demo / Demo@123456`（或 `.env` 中的 `DEMO_*`），点击「一键填入」后可直接登录。

## Docker / Compose

`demo` 分支的 `docker-compose.yml` 默认传入演示环境变量，部署时：

```bash
cp .env.example .env           # 填写 APP_KEY / JWT_SECRET / ADMIN_JWT_SECRET 等
make docker-up                 # app + mysql + redis，启动自动 migrate
make docker-seed               # 运行 seed（含 demo seeder）
```

部署到公网 Demo 站时建议：

- `DOCKER_APP_ENV=production` 并配置 `COOKIE_SECURE=true`、`SESSION_SECURE=true`、HTTPS
- 使用独立的演示数据库/Redis，定期重置数据
- 不要将 `demo` 分支的 `.env.example`/compose 演示默认值直接合并回 `main`
