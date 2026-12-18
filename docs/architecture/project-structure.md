# 项目目录结构规划（多端隔离）

> 状态：已确认｜日期：2026-12-18
> 关联代码：`internal/models/`、`internal/repositories/`、`internal/services/`、`internal/handlers/`、`internal/requests/`、`app/`
> 契约：`docs/architecture/admin-frontend-api-analysis.md`、`docs/product/admin-backend-integration.md`
> 取代：无｜被取代：无

## 1. 问题与结论

脚手架默认把所有业务层平铺在根包（`internal/services`、`internal/handlers`、`internal/requests` …），适合单端小项目。本项目后续会并行增加 **管理后台、C 端、代理商端、商户端** 多个端和大量业务域，平铺会演化成几百文件的巨包。

结论（2026-12-18 已确认）：

- **数据层公用**：所有端共享 `internal/models` 与 `internal/repositories`。
- **业务服务按域共享**：`internal/services/<domain>/`，一个域一个 Go 包，可被多个端复用。
- **HTTP 入口按端隔离**：`internal/handlers/<port>/` 与 `internal/requests/<port>/` 各为一个 Go 包，包内按业务域拆文件（`<domain>_handler.go` / `<domain>_request.go`），不为每个小 handler/request 单独建包。
- **框架固定目录不改**：`app/`、`database/migrations/`、`database/{seeders,factories}`、`internal/{events,listeners,jobs,tasks,policies}` 保持脚手架约定。

## 2. 目录布局

```text
internal/
├── models/                        # 公用模型（全端共享；axon make model）
│   ├── admin_user.go
│   └── ...
├── repositories/                  # 公用基础仓储（全端共享；axon make repository）
│   ├── admin_user.go
│   └── ...
├── services/                      # 共享业务域（一个域一个包，不是巨包）
│   ├── auth/                      # 管理后台登录/会话/验证码/个人中心
│   ├── rbac/                      # 角色/菜单权限解析、PermissionService
│   ├── menu/                      # 动态菜单/菜单管理
│   ├── shell/                     # 品牌/工作台/通知读取
│   ├── user/                      # 用户管理/临时权限/导出
│   ├── role/                      # 角色与权限分配
│   ├── dept/                      # 组织部门树
│   ├── post/                      # 岗位管理
│   ├── dict/                      # 数据字典(类型/条目/导入)
│   ├── site/                      # 站点品牌/安全/存储设置
│   ├── clientconfig/              # 客户端配置下发
│   ├── sysconfig/                 # sys_config 存储与安全策略
│   ├── attachment/                # 附件上传/分片/秒传/回收站/图片变体/文件服务
│   ├── storage/                   # 存储渠道管理/动态存储驱动/默认渠道
│   ├── notify/                    # 站内广播通知/已读状态/告警外发
│   ├── audit/                     # 操作/登录审计日志查询与导出
│   ├── monitor/                   # 运行信息/Redis缓存/慢查询/系统日志
│   ├── cron/                      # 定时任务/调度器/内置动作/执行日志
│   ├── email/                     # 邮件渠道/模版/预览测试/发送日志
│   ├── sms/                       # 短信渠道/模版/测试发送/发送日志
│   ├── oauth/                     # 三方登录渠道配置/密钥脱敏/自检
│   ├── pay/                       # 支付渠道配置/密钥脱敏/自检
│   └── <domain>/                  # 后续域：order/payment...
├── observability/                 # 请求流量指标采集与监控辅助
├── handlers/                      # HTTP 接入（按端一个包，包内按域拆文件）
│   ├── media/
│   │   └── file_handler.go        # 公开 /storage/:id/:name 与私有 /files/:id 文件访问
│   ├── admin/
│   │   ├── auth_handler.go
│   │   ├── menu_handler.go
│   │   ├── shell_handler.go
│   │   └── <domain>_handler.go
│   ├── member/                    # C 端（后续）
│   ├── agent/                     # 代理商端（后续）
│   └── merchant/                  # 商户端（后续）
├── requests/                      # 请求 DTO（按端一个包，包内按域拆文件）
│   ├── admin/
│   │   ├── auth_request.go
│   │   ├── menu_request.go
│   │   └── <domain>_request.go
│   └── member/
├── shared/                        # 跨服务域共享的错误/工具（不放业务逻辑）
├── events/ listeners/ jobs/ tasks/ policies/   # 框架注册表（固定位置）
app/
├── providers.go                   # providerList / Commands / 向 RouteServiceProvider 注入 Middleware()
├── providers/                     # 业务 ServiceProvider 包(package providers)
│   ├── provider_admin.go          # 管理后台端装配(service + handler + 路由)
│   ├── provider_app.go            # factories/seeders/policies 绑定
│   ├── provider_routes.go         # 中间件安装 + 路由挂载(中间件列表由 providers.go 注入)
│   ├── provider_events.go         # 事件/监听器绑定
│   ├── provider_jobs.go           # 队列处理器绑定
│   ├── provider_cron.go           # cron dispatcher/任务绑定
│   └── provider_member.go         # 后续各端各一个
├── routes/
│   ├── routes.go                  # Register(r)
│   ├── admin.go                   # 管理后台端路由表
│   ├── files.go                   # 附件公开/签名文件路由(RegisterFiles)
│   └── member.go
├── middleware/
│   └── middleware_observability.go # 业务中间件(package middleware, axon make middleware middleware/Observability)
├── middleware.go / console/ / drivers.go / configure.go
database/
├── seeders/                       # axon make seeder
├── factories/                     # axon make factory
└── migrations/                    # goose SQL 迁移(全局一份, axon make migration 输出)
```

## 3. 职责与依赖方向

```text
internal/handlers/<port>（package admin/member/...，各域 *_handler.go）
    -> internal/requests/<port>（同端 *_request.go）
    -> internal/services/<domain>
internal/services/<domain>         -> internal/models + internal/repositories + internal/shared
internal/models                    -> 框架层（不反向依赖）
internal/repositories              -> internal/models
app/routes/<port>.go               -> internal/handlers/<port>（仅路由表）
app/providers/provider_<port>.go   -> service + handler 构造并挂载路由
```

- handler 只做 HTTP 适配（绑定/校验/调用 service/响应），不写业务 SQL；同端所有 handler 共用一个 `package admin`（或 `member` 等），按域拆文件，避免大量一个文件一个包。
- service 不处理 HTTP 细节；一个域一个包，跨端复用；端专属逻辑差异明显时在同域内按参数区分或另开域包。
- service 文件组织：参数/返回/分页/Query 结构体留在同一 service 包，规模变大时拆到 `types.go`（不跨包搬移；只有跨服务共享类型才提升到 `internal/shared` 或独立 contract 包）；方法按子领域拆文件（如 `email/{service,types,channel,template,send,log}.go`、`sms/{service,types,channel,template,send,log}.go`、`cron/{service,types,task,validate,execute,log}.go`、`dict/{service,types,type,item,import}.go`、`auth/{service,login,profile,profile_2fa,challenge,totp,trusted_device}.go`、`user/{service,query,user,extra,super_admin}.go`、`monitor/{service,types,info,redis,mysql,logs,system,runtime_info}.go`）；所有 service 文件控制在约 350 行内。
- 分页与响应：service 分页入参使用框架 `database.Query`（嵌入业务 Query 或直接传参），分页结果统一 `*database.ListResult[T]`，handler 用 `c.Success(res.Items, c.Paginate(...))`；业务响应载荷使用 `types.go` 中的类型化结构（公共 `response.IDResult`），禁止 `map[string]any` 作为响应数据；前端 `utils/http/index.ts` 把顶层 `pagination` 归一化为页面现有 `data.items/total/page/page_size` 结构。
- 跨端禁止直接 import 其他端的 `handlers/<port>` / `requests/<port>` 包；共享能力放 `services/<domain>`。
- `internal/shared/` 只放无业务语义的共享错误/工具，避免成为杂物间。

## 4. 与框架命令的配合

- Axon v0.2.11 下除 `migration` 外的生成器均支持 `<dir>/<Name>` 子目录前缀，按本项目目标路径直接生成：
  - service → `internal/services/<domain>/`（`axon make service <domain>/<Name>`，按 `service.go` + 子域文件整理）
  - handler → `internal/handlers/<port>/`（`axon make handler admin/<Name>`，整理为 `*_handler.go`，同端共用一个包）
  - request → `internal/requests/<port>/`（`axon make request admin/<Name>`，整理为 `*_request.go`）
  - middleware → `app/middleware/`（`axon make middleware middleware/<Name>`）
  - provider → `app/providers/`（`axon make provider providers/<Name>`）
- `axon make migration <name>` 固定输出 `database/migrations/<ts>_<name>.sql`。

## 5. 新增端 / 新增域的步骤

1. 共享数据变化：`internal/models`、`internal/repositories` 与 `database/migrations/`（所有端可见）。
2. 共享业务：新增 `internal/services/<domain>/`，测试同包。
3. 端接口：在 `internal/requests/<port>/<domain>_request.go` 与 `internal/handlers/<port>/<domain>_handler.go` 增加 DTO 与 handler（同一端共用一个包）。
4. 装配：在 `app/providers/provider_<port>.go` 构造 `service`/`handler` 并调用 `app/routes/<port>.go` 的路由注册函数；该端独立 guard 配置在 `config.toml` + `internal/services/auth`（或对应端 auth 域）定义 guard 常量。
5. 新端：复制 `providers/provider_<port>.go` / `routes/<port>.go` 并在 `app/providers.go` 的 `providerList` 注册。
