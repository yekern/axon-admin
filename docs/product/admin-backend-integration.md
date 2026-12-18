# 管理后台前后端对接（axon-admin）

> 状态：已确认｜日期：2026-12-18
> 关联代码：`resources/apps/manager/`、`app/`、`internal/`、`database/migrations/`、`config.toml`
> 契约：`docs/architecture/admin-frontend-api-analysis.md`
> 取代：无｜被取代：无

## 1. 背景与问题

`resources/apps/manager` 是从旧项目迁入的完整管理后台前端（Vue 3 + Element Plus，约 150 个 API 调用点，覆盖认证、权限/组织、系统配置、附件、通知、cron、审计、邮件/短信/支付/三方登录、监控等 15+ 域）。后端目前是清理后的 Axon 项目骨架，只有健康检查与框架装配。

前端按旧项目后端契约编写（HTTP 200 + `success/code` 信封、旧错误码、`/admin/api` 前缀、动态菜单数据结构等），而 Axon 使用标准信封 `{code,message,data,request_id}` + HTTP 状态码语义。若一次性实现全部域，范围过大、契约风险高；需要先形成单一事实源的接口分析，再按可独立验收的切片逐片实现，每片同步更新文档。

## 2. 目标 / 非目标

### 目标

- 让 `resources/apps/manager` 能由 Axon 后端完整托管并跑通核心路径（登录 → 动态菜单 → 工作台壳），最终按域逐步补齐全部前端页面依赖的接口。
- 明确前后端唯一契约（信封、错误码、鉴权、权限模型、菜单结构、静态托管路径、端口），后续每个域按同一规范扩展。
- 每个切片先补设计/验收线，再开发、验证、回填文档；一次只交付一个可演示/可验证的行为。
- 复用 Axon 既有能力（router、JWT/auth、RBAC、validator、i18n、captcha、cache、gorm/migrations/seed、static handler、cron/mail/sms/filesystem 等），不重复造轮子、不修改框架模块缓存。

### 非目标

- 不重写前端页面/视觉/交互（除非契约适配需要的最小改动，范围见 Q-01）。
- 不在一个切片内实现全部 15+ 业务域；未实现页面不挂菜单，避免死链。
- 不迁移旧项目数据库与历史数据；从新库 + seed 起步（见 Q-05）。
- 首期不实现 2FA/TOTP、受信设备、登录风控、邮件/短信/支付真实发送、监控采集等完整能力（按切片后续补充，见 Q-04）。
- 不改动 Axon 框架依赖源码，仅通过项目代码/Provider/配置扩展。

## 3. 角色与权限

- **超级管理员**：角色 `admin`（role code），拥有通配权限 `*:*:*`（前端 `matchPerms` 放行全部 `v-auth`；Axon RBAC 使用 `*` 超管短路）。由 seed 创建，可管理菜单/角色/用户。
- **普通后台用户**：通过角色关联菜单/按钮获得权限；登录与 `auth/userinfo` 返回 `roles` 与 `permissions` 数组；服务端按权限过滤 `auth/menus` 与校验接口权限。
- **未登录/失效会话**：所有 `/admin/api` 受保护接口返回 `code=10002` 语义（HTTP 状态码取决于 Q-01 决策），触发前端统一登出。
- **权限码命名**：沿用前端现有按钮权限码习惯（如 `permission:menu:add/edit/del`、`permission:user:*`、`site:security:save`、`profile:update` 等），由菜单（type=2 按钮）的 `permission` 字段维护，不另造一套。
- **个人基础权限**：`profile:update`、`profile:password` 对所有已登录用户可见/可用（或由默认角色授予，确认后定）。

## 4. 需求（FR）

| 编号 | 优先级 | 需求 | 验收要点 |
|---|---|---|---|
| FR-01 | P0 | **静态托管**：前端 `pnpm build:manager` 产物由 Axon `serve` 在 `/manager/` 提供（`/manager`、`/manager/`、`/manager/logo.webp`、`/manager/static/*` 可访问）；构建输出目录与 Axon 静态目录（`[vite] public_dir`）对齐；默认平台配置内联前端 JS（无 `platform-config.json`）；清理旧 `internal/web/manager` 产物 | 构建后 `go run . serve`，`curl -I /manager/` 返回 200 且内容为 `index.html`；静态资源 200 |
| FR-02 | P0 | **接口契约适配**：所有后台接口挂载在 `/admin/api`；按 Q-01 决策统一信封/HTTP 状态/`success`/`request_id`；前端 `isOk`/`errText`/全局 10002 登出行为可用；公开写接口（登录/刷新）不受 CSRF 拦截 | 契约决策落地后，前端请求能正确解析成功/失败与 request_id；未登录调用受保护接口触发登出路径 |
| FR-03 | P0 | **认证与会话**：用户名密码登录（bcrypt 校验）、Axon JWT access+refresh 签发与轮换、刷新、登出（吊销 refresh）、`auth/userinfo`、`auth/profile` 读写、`auth/change-password`、`auth/verify-password`；登录响应 data 字段与前端 `UserResult` 对齐（`accessToken/refreshToken/expires/avatar/username/nickname/roles/permissions`） | 登录成功写会话并进入后台；刷新后旧 refresh 失效、新对可用；登出后 refresh 不可用；改密后旧密码不能登录 |
| FR-04 | P0 | **登录保护**（按 Q-04）：渐进式图形验证码（连续失败阈值触发、10009/10010 语义、Axon captcha 一次性消费）；失败计数与临时锁定（10011）；`GET auth/captcha` 返回 `{captcha_id,captcha_image,captcha_enabled}` | 连续错误达到阈值后登录要求验证码；错误验证码被拒绝；锁定窗口内登录返回锁定语义 |
| FR-05 | P0 | **RBAC 与动态菜单**：建立管理员/角色/菜单/关联表；`GET auth/menus` 按当前用户权限返回动态路由树（字段满足 `addAsyncRoutes`：`path/name/component/meta{title,icon,rank,showLink}/children`，`component` 子串可匹配 `src/views/**`）；`permissions` 返回按钮权限（超管 `*:*:*`）；Axon RBAC Authorizer 注入业务权限 provider，角色/菜单变更后缓存失效 | 超管登录后侧边栏出现种子菜单并可跳转页面；无权限角色看不到对应菜单且接口拒绝；修改菜单权限后刷新生效 |
| FR-06 | P1 | **菜单管理 CRUD**（首个业务域切片）：`menu/list`、`menu/detail`、`menu/create`、`menu/update`、`menu/delete`，字段与前端菜单页一致（`id,pid,name,title,title_i18n,type,icon,path,component,permission,sort,is_visible,status,children`）；自带权限码 `permission:menu:list/add/edit/del`；删除保护（有子菜单拒绝） | 在后台菜单页可完成新增/编辑/删除目录、菜单、按钮；刷新后动态路由与按钮权限随之变化 |
| FR-07 | P0 | **后台壳依赖**：`GET brand`（公开、无 token，返回 BrandVO 默认/配置值）；`GET dashboard/overview`（真实用户统计 + 14 日趋势，未建域指标为 0）；`GET notify/unread`、`GET notify/list`、`POST notify/read`（空态可用，轮询无报错） | 登录后控制台无 404/错误弹窗；welcome 页展示数据；通知铃铛轮询正常 |
| FR-08 | P0 | **初始化数据与迁移**：goose 迁移建表；`go run . seed` 幂等创建超管、管理员角色、基础菜单/按钮及角色授权；初始管理员凭据写入文档（密码可环境变量覆盖） | 干净库 `go run . migrate && go run . seed` 成功；可用初始管理员登录 |
| FR-09 | P1+ | **后续业务域按切片补齐**（每片单独确认/设计/验收，不一次全做）：用户/角色/组织/岗位 → 字典/站点设置/客户端配置 → 附件/存储/上传 → 通知 → 定时任务 → 审计 → 邮件/短信/支付/三方登录 → 监控 | 每域按分析文档接口清单与前端 DTO 验收；完成一域补一域文档与索引 |
| FR-10 | P0 | **文档同步**：每个切片完成后回填实际迁移编号、路由、权限码、错误码、实际验收命令与结果；更新 `docs/README.md` 索引与规格/任务记录 | 文档与代码一致；链接可达 |

## 5. 范围分期（初步，门 3 再拆任务切片）

| 阶段 | 内容 | 产出 |
|---|---|---|
| S0（已完成） | 前端接口/架构分析 + 需求草案 | 本文档 + `admin-frontend-api-analysis.md` |
| S1（建议首个切片） | 平台底座 + 登录闭环：静态托管、契约适配、Axon JWT 登录/刷新/登出/用户信息/资料/改密、验证码保护、RBAC 骨架与动态菜单种子、`brand`、`dashboard/overview`、`notify` 空态、迁移与 seed | `/manager/` 可登录进入后台首页与动态菜单 |
| S2 | 菜单管理 CRUD（`permission:menu:*`）+ 权限缓存失效 | 后台菜单页可用，新增菜单刷新后生效 |
| S3 | 用户管理 + 角色管理 + 角色授权菜单 + 部门/岗位 | 权限/组织域闭环 |
| S4 | 字典、客户端配置、站点设置（品牌/安全/存储策略）、文件上传/附件/存储渠道 | 系统配置与附件域 |
| S5 | 通知（落库/全员推送/告警）、定时任务（任务与日志）、审计日志（记录中间件 + 查询） | 运维域 |
| S6 | 邮件、短信、支付、三方登录渠道与模板/日志 | 渠道域 |
| S7 | 监控（运行信息/Redis/慢查询/日志）与剩余页面 | 收尾对齐全部 150 个调用点 |

## 6. 边界与失败降级

- **缓存不可用**：Axon refresh token、验证码、RBAC 缓存依赖 cache（默认 memory，生产建议 Redis）；不可用时应 fail-closed（刷新/验证失败，不放行），并在日志记录原因。
- **账号状态**：停用/删除账号登录与既有 token 访问应被拒绝（10002/10016 语义按 Q-01 决策）；修改密码/重置 2FA/强制下线应吊销该用户 refresh 系列（access 有效期内仍有效，必要时缩短 `jwt.ttl`）。
- **未登录/过期/越权**：统一返回 10002（登出）或 10003（无权限），不泄漏内部错误；服务端日志保留底层错误与 request_id。
- **并发与缓存一致性**：菜单/角色授权变更后使 RBAC 权限缓存失效（`InvalidateAll`/`InvalidateUser`），避免旧权限残留。
- **静态产物缺失**：`public/manager` 不存在时服务仍可启动（Axon StaticHandler 回退路由 404），文档需提示先构建。
- **开发代理/端口**：统一后端端口（当前 `config.toml` = 28080）与 `vite.config.ts` 代理目标，避免本地联调 404。
- **ID 与精度**：雪花 ID 超过 JS 安全整数，API 输出 ID 使用字符串（见 Q-05）。
- **未实现页面**：不给未实现域下发菜单，避免点击后 404/报错噪音；随切片逐步开放。
- **安全**：密码使用 bcrypt；不在日志/响应中输出密码哈希/密钥；上传与富文本域落地前单独评审。

## 7. 验收（AC）

| 编号 | 场景 | 预期 | 证据（实现后回填） |
|---|---|---|---|
| AC-01 | 构建并启动，访问 `/manager/` | 返回 `index.html`，静态资源/logo 均 200 | 通过（2026-12-18）：`pnpm build:manager` 输出 `public/manager/`；`serve` 28080；`curl` `/manager/`、`/manager`、`/manager/logo.webp`、`/manager/static/js/index-*.js` 均 200；后续维护已移除 `platform-config.json`（默认配置内联 JS），该文件 404 但管理后台仍正常挂载 |
| AC-02 | 干净库初始化 | `go run . migrate && go run . seed` 成功且幂等，生成可登录超管 | 通过（2026-12-18）：MySQL `axon_admin_dev` 迁移成功；seed 后 `admin_user=1/admin_role=1/admin_menu=5/admin_user_role=1/admin_role_menu=5`，重复 seed 计数不变 |
| AC-03 | 登录/刷新/登出 | 登录返回完整会话字段；刷新轮换成功且旧 refresh 被拒；登出后 refresh 失效 | 通过（2026-12-18）：`curl` 登录 200/`code=0`/`roles=["admin"]`/`permissions=["*:*:*"]`/`expires` RFC3339；refresh 轮换成功，旧 refresh 重用 401/10002 且新 refresh 同族被吊销；logout 后 refresh 401/10002；改密旧密码 422/10001、成功后再登录与改回均通过 |
| AC-04 | 验证码保护 | 失败满阈值后要求验证码；错码 10010；锁定窗口返回 10011 | 通过（2026-12-18）：guest 连续 3 次错误 401/10002；第 4 次 422/10009；`GET auth/captcha` 返回 `data:image/png;base64,...`；错码 422/10010；有效验证码错误密码计数到 4（401/10002），第 5 次 429/10011，后续保持 429/10011 |
| AC-05 | 登录后壳 | 浏览器登录进入后台，侧边菜单显示种子菜单，无 404/错误弹窗；刷新页面保持会话 | 通过（2026-12-18，Chromium 1440×900）：`/manager/` → 登录 → `#/welcome` 展示用户统计/趋势/最近动态；侧边栏显示「菜单管理」（目录下单项折叠）；刷新保持会话；进入 `#/system/menu` 列表显示 System 树；UI 退出回 `#/login`，cookies/localStorage 会话已清除。观察记录：登录页存在前端既有 `LoginBackground` canvas `IndexSizeError`（与本次对接无关，未改动） |
| AC-06 | 权限隔离 | 普通角色看不到未授权菜单，直接调用无权限接口返回 10003；超管全通 | 通过（2026-12-18）：临时创建 `viewer` 角色/用户：登录 `permissions=["profile:update","profile:password"]`、`auth/menus=[]`、`menu/list` 返回 403/`10003`；清理测试数据；admin 全部 200 |
| AC-07 | 菜单管理切片（S2） | 后台可增改删菜单/按钮；刷新导航与按钮权限同步变化 | 通过（2026-12-18）：`curl` 完成目录/菜单/按钮新增、详情、更新（标题/多语言/排序/权限/可见性）、删除；重复名称、父子环、带子菜单删除、引用中权限码删除/改名均返回 422/`10001` 中文提示；`viewer` 授权+菜单变更后缓存失效后 `menu/list` 由 403 变 200；浏览器菜单页「新增」目录成功，API 建子菜单后刷新出现侧边栏入口，删除后刷新消失；测试数据已清理（活跃菜单 5、授权 5） |
| AC-08 | 回归 | `go build ./...`、`go test ./...`、`pnpm -F manager typecheck` 通过 | 通过（2026-12-18）：`go build ./...`、`go test ./...`（`app/middleware`、`internal/observability`、`internal/services/{attachment,audit,auth,clientconfig,cron,dept,dict,email,menu,monitor,notify,oauth,pay,post,rbac,role,shell,site,sms,storage,sysconfig,user}`、`internal/shared/{cleanup,pagination,xlsx}` 测试全部通过）、`pnpm -F manager typecheck` 通过 |
| AC-09 | 用户/角色/组织管理（S3） | 用户、角色、部门、岗位可管理；临时权限、强制下线、临时账号有效期生效 | 通过（2026-12-18）：`curl` 完成部门树/岗位/角色/用户 CRUD（含部门过滤 `include_children`、`no_dept`、多部门/岗位/角色、角色数据范围部门、角色授权覆盖）；`alice` 登录后权限随角色生效、越权 403/`10003`；kick/revoke 后旧 token 401/`10002`；临时按钮权限 grant 后立即生效、revoke 后失效并强制重登；到期账号登录 403/`10016`、旧会话 401/`10002`；重复用户名/角色标识/岗位编码、带子部门/用户删除部门、已分配用户删除岗位/角色、删除内置管理员/角色均被 422 拒绝；`GET user/export` 返回合法 xlsx（unzip 可读取含数据）；浏览器菜单出现组织架构/角色管理/岗位管理并正常加载，UI 新增岗位成功；测试数据已清理（用户 1、角色 1、菜单 25、岗位/部门/关联 0） |
| AC-10 | 字典/站点设置/客户端配置（S4） | 字典类型/条目可管、模板下载/导入；品牌/安全/存储设置持久化并生效；客户端配置下发/移除且敏感键受保护 | 通过（2026-12-18）：字典类型/条目 CRUD、重复校验、模板 xlsx 下载、导入 6 行返回 `success=1/errors=5`（行级错误含重复值/缺标签/非法状态/非法排序）；品牌保存后公开 `/brand` 生效，非法颜色/圆角 422；安全设置生效：关闭 `captcha_enabled` 后登录跳过验证码挑战、密码最小长度/复杂度策略拦截/放行正确、`single_session` 打开后第二次登录使旧 access token 与旧 refresh token 均 401/`10002`；存储设置保存/读取与非法上限/分片阈值 422；客户端配置候选 24 键（值隐藏、敏感键 `storage.image_service_key/salt` 不在候选）、敏感键下发 422、string/bool/int/json/image 校验、publish/remove 保留值与候选切换正确；浏览器字典页/站点设置三 Tab/客户端配置页正常加载数据；测试数据清理后 `configs=0 dict_types=0 dict_items=0 users=1 menus=41` |
| AC-11 | 附件 / 文件管理（S5） | 上传/秒传/分片可用；附件列表/模块/回收站/恢复/彻底删除/导出；公开与私有签名访问；与品牌/客户端配置/工作台统计联动 | 通过（2026-12-18）：单个上传与同模块同内容秒传复用、跨模块独立;禁止类型 html 返回 20402、伪造 png 内容不符 20407、超限 20401;PNG 1600×900 自动生成 320×180 缩略图与 1280×720 预览图;200KB 文件 4 分片上传 merge 后 sha256 与源一致,缺会话 20405/坏索引 20408;限流 20403、日配额 20404;回收站删除后 URL/公开文件 404、恢复 200、彻底删除后对象与记录均清理;私有 visibility 签名 `/files/<id>?exp=&sig=` 可访问、篡改签名 403、公开路径 404;品牌 Logo 与客户端配置 image 值均返回附件 URL;工作台附件统计随上传更新;附件页 UI 展示缩略图并通过 ReAssetPicker 上传成功;测试数据清理后 `sys_attachment=0 configs=0 menus=46` |
| AC-12 | 存储渠道管理（S6） | 渠道 CRUD/密钥加密脱敏/默认切换/删除保护/连通性测试；附件按默认渠道上传，删除渠道不影响历史附件 | 通过（2026-12-18）：seed 默认「本地存储」渠道;本地渠道测试 200;上传附件记录 `channel_id` 指向默认渠道且 URL 可访问;MinIO 渠道密钥加密落库(前缀 `v3:`)且列表遮蔽 `********`、更新留空保留密文、切换驱动缺密钥 422;不可达 MinIO 测试返回 422 连接失败;默认渠道不可停用/取消默认/删除最后一个;删除默认自动提升下一启用渠道;上传切到备用渠道后记录对应 `channel_id`,切换默认并删除该渠道后历史附件 URL 仍 200;浏览器渠道页加载、测试按钮提示「存储渠道读写正常」、UI「新增」本地渠道成功;清理后启用渠道 1、附件 0、菜单 51 |
| AC-13 | 通知 / 审计 / 监控（S7） | 站内通知广播/未读/已读/幂等发布;外发告警 Webhook 签名与邮件;操作与登录审计记录/筛选/脱敏/导出;运行信息/缓存/慢查询/系统日志监控 | 通过（2026-12-18）:错误密码登录审计记录 `auditbad`(success=N/resp_code=10002/ip_region=局域网/resp_body 空)、成功登录记录 `admin`;通知创建含 `Idempotency-Key` 幂等复用、非法站内链接 422、分页/未读数/单条与全部已读;告警设置回显 `webhook_secret_set` 不回显明文、清除后 false;error 级通知触发 Webhook(`X-Axon-Event=notify.alert`,`X-Axon-Signature` HMAC-SHA256 校验通过);审计请求体密钥字段脱敏为 `***`;操作日志/登录日志导出 xlsx 合法;`monitor/info` 返回 health=ok(db/redis/memory/disk/heap/pool/http5xx)、macOS 主机内存/磁盘/负载、Go 运行时、MySQL 版本/连接池、Redis INFO、流量指标与趋势;缓存 overview 14 个前缀、扫描/删除缓存键并落审计;MySQL processlist 接口返回;临时日志文件列表/tail(最后 2 行 truncated)/下载与路径穿越 422;工作台审计统计/最近日志/趋势回填;浏览器通知中心/告警 Tab、操作日志/登录日志、运行信息(SYSTEM NOMINAL)、缓存管理、系统日志页均加载正常;清理后 notifications/reads/configs/audit_logs=0、menus=65 |
| AC-14 | 定时任务 / 队列 / 邮件 / 短信（S8） | 定时任务 CRUD/调度/手动执行/日志；队列任务可被 worker 消费；邮件/短信渠道、模版、预览/测试发送与日志可用 | 通过(2026-12-18):cron 5 段自动补秒、非法表达式/动作/请求头 422；每秒 HTTP 任务按 `@every 1s` 调度执行并捕获 `X-Test` 请求头与 POST body、日志 success/http_code 200；失败 HTTP 任务手动执行返回 `status=fail`/`HTTP 状态码 500` 并写失败日志；内置 `system.cleanup_temp` 手动成功；启停/更新/删除及日志保留生效；队列 `worker` 启动 `jobs=[system.cleanup_temp]`，通过 cron 动作 `system.queue_cleanup_temp` 投递消息后 worker 消费并清理旧临时文件；邮件 mock/SMTP 渠道校验、密码脱敏/留空保留、默认渠道规则、模版占位符提取/预览/mock 发送成功、不可达 SMTP 发送失败落日志、日志分页；短信 mock/aliyun 渠道校验、密钥脱敏/留空保留、模板参数校验、mock 测试发送成功写日志、有模板渠道禁止删除、默认渠道自动提升；浏览器 8 个页面（任务/日志/邮件渠道/模版/日志/短信渠道/模版/日志）均正常加载；清理后菜单/授权 97、cron/email/sms 测试数据 0 |
| AC-15 | 三方登录 / 支付渠道（S9） | OAuth 渠道与支付渠道 CRUD/启停；密钥加密脱敏、留空保持；支付宝 extra_json 合并语义；配置自检 | 通过（2026-12-18）：OAuth 微信/支付宝渠道创建成功，重复平台/未知平台 422；密钥字段密文入库（前缀 `v3:`、明文匹配 0），列表恒返回 `********`；支付宝 `extra_json` 的 `alipay_public_key` 加密存储并脱敏、`gateway` 明文；状态切换提交空 `secret`/空 `extra_json` 时保留已有密钥/公钥/网关，仅提交 `gateway` 可清空网关且保留公钥；非法 `extra_json`/driver 变更 422；不完整配置自检返回缺失字段，补齐后 200；支付 Mock/微信/支付宝渠道创建、重复/缺字段/非法回调/非法网关 422；APIv3 密钥/商户私钥/应用私钥/支付宝公钥密文入库且列表脱敏；状态切换空密钥保持、driver 变更 422；删除 mock 后释放类型并可重建；自检接口均 200 且不发起真实外部请求；浏览器三方登录/支付渠道页加载正常并点击自检弹出「配置字段完整」；审计记录带 oauth/pay 模块标签；清理后 oauth/pay 渠道 0、menus=106、role_menus=106 |
| AC-16 | 两步验证 / 受信设备 | TOTP 绑定/激活/登录挑战/恢复码/关闭/重生成；受信设备记录与撤销；强制绑定开关；管理员重置 2FA | 通过（2026-12-18）：绑定 setup 返回 Base32 secret 与 otpauth URL，status 进入 pending；activate 错码 422/`10013`，正确动态码激活后 status enabled、bound_at>0、恢复码 10 个且 secret 密文前缀 `v3:`；重生成恢复码 10 个且旧码失效；密码登录返回 `require_2fa=true` + 32 位 challenge_token + expires_in=300 且无 accessToken；错误动态码 `10013`、成功后挑战复用 `10012`；动态码登录成功，恢复码登录后 `recovery_codes_left=9` 且复用 `10013`；`remember_device=true` 写 HttpOnly cookie，受信设备列表返回 label/last_ip/current，单条/全部撤销并清除 cookie；关闭 2FA 后旧 token 401/`10002`、密码登录直通；`security.require_2fa=true` 时返回 `require_2fa_bind`，bind/setup + bind/activate 返回会话与恢复码；管理员 `user/reset-2fa` 删除绑定并强制下线；审计认证请求体 `code` 脱敏为 `***`；浏览器登录进入两步验证步骤，6 位动态码输满自动登录成功，个人中心显示已开启/剩余恢复码 10，信任设备显示 `Chrome · macOS` 当前设备；清理后 totp/recovery/trusted/audit/configs 均为 0 |
| AC-17 | 工程维护（迁移目录 / gitignore / platform-config / 超级管理员保护 / service 结构） | 迁移统一到 `database/migrations`；`.gitignore` 覆盖运行时与前端构建产物；移除 `platform-config.json` 并内联默认配置；内置/最后一个超级管理员不可删除或绕过；service 结构约定落地 | 通过（2026-12-18）：9 个 SQL 迁移全部在 `database/migrations/`，`migrate:status` 显示全部 `ran`，`axon make migration` 输出到新目录，`migrations` 根目录已移除；临时 git 仓验证 `public/manager/`、`resources/apps/manager/dist/`、`node_modules/`、`.env`、`storage/` 被忽略且 `.env.example`、`database/migrations/` 保留；`platform-config.json` 源码/构建产物均不存在，`pnpm -F manager typecheck` 与 build 通过，`/manager/` 200、`/manager/platform-config.json` 404，浏览器管理后台正常挂载；超级管理员删除/改名/停用/设有效期/移除超管角色/删除超管角色均返回 422，前端禁用内置管理员与超管角色删除入口；`go build ./...` 通过 |
| AC-18 | Service 拆分 / 框架分页 / 类型化响应 | 大 service 在业务域包内按职责拆文件；分页统一用 Axon 分页器与标准信封；handler/service 响应不再返回 map[string]any | 通过（2026-12-18）：所有 service 文件 ≤350 行（email/sms/cron/dict/role/menu/attachment/auth/user/monitor/storage/notify/oauth/pay 已按 types + 子域文件拆分）；分页查询统一嵌入 database.Query，结果统一 `*database.ListResult[T]`，handler 统一 `c.Success(res.Items, c.Paginate(...))`，API `role/list`/`user/list` 返回 `{data:[...],pagination:{total,page,page_size}}`；前端 `utils/http/index.ts` 将 `pagination` 归一化为既有 `data.items/total` 结构；所有响应 map 已替换为类型化结构（公共 `response.IDResult` 及各域 types）；`rg` 无 handler/service 响应 map；浏览器角色管理显示超级管理员行、操作日志显示登录审计行；`go build ./...`、`go test ./...`、`pnpm -F manager typecheck/build` 通过 |
| AC-19 | 业务闭环 / 安全审查 / 前端 E2E | 修复确认的权限越权、数据一致性、密钥与审计泄露、附件与出站 SSRF 问题；补齐前端关键交互缺口；增加 Playwright E2E | 通过（2026-12-18）：禁用角色的权限/菜单失效；非超管授予超管角色、编辑超管账号、越范围临时权限、直接删除/停用/重置超管均返回 422/`10001`；软删唯一键重建返回 422；停用渠道不能建为默认；工作台 `jobs` 统计生效；审计 `api_v3_key/image_service_key/image_service_salt/config_value` 等脱敏，登录日志仅登录路径且含 2FA 登录；`clientconfig` 跨域改写需对应领域权限；`site/security`、`site/storage` GET 需 `site:settings:list`，imgproxy key/salt 加密存储且接口脱敏；附件私有访问/分片归属/去重归属/危险扩展名/文件 CSP/图片像素上限已加固；cron/notify 出站走 Axon SafeURL；2FA 挑战 5 次上限、用户名锁定键大小写归一；xlsx 归档条数与大小上限；前端角色权限抽屉加载守卫/空权限保存/异常处理、会话过期公开接口白名单、强制绑定 2FA 开关与加载守卫、弱密码弹窗保留、监控日志/CPU、API 类型对齐；`go build ./...`、`go test ./...`、`pnpm -F manager typecheck/build`、`pnpm -F manager e2e` 全部通过 |

| 编号 | 问题 | 确认结果（2026-12-18） |
|---|---|---|
| Q-01 | 响应契约方向 | **用户决策：重写接入，功能不变；后端写新接口（Axon 标准契约），前端重新接入。** 即后端保持 `{code,message,data,request_id}` + HTTP 状态码语义；前端改 `src/utils/http/index.ts` 拦截器：把成功信封归一化 `success = (code === 0)`，把带信封的 HTTP 4xx/5xx 转成业务响应（统一走 `isOk/errText` 与 10002 登出逻辑）；页面功能/交互不变 |
| Q-02 | JWT guard | **独立 `admin` guard**：`[jwt.guards.admin]` + `ADMIN_JWT_SECRET`（旧 `AXON_JWT_GUARDS_ADMIN_SECRET` 自动映射仍兼容），后台接口统一 `.Guard("admin").Auth()` |
| Q-03 | 第一个切片 | **S1 登录闭环**：静态托管 + 契约适配 + 登录/刷新/登出/用户信息/资料/改密 + 图形验证码 + 动态菜单与 seed（含只读 `menu/list` 以支撑种子菜单页）+ `brand`/`dashboard/overview`/`notify` 空态；菜单 CRUD 留 S2 |
| Q-04 | 首期安全范围 | **图形验证码随登录切片**（3 次失败要求、5 次锁定 15 分钟，Axon captcha + 缓存计数）；2FA/受信设备/风控后续切片（当期 `2fa/status` 返回未启用、`trusted-devices` 返回空列表，避免个人中心首屏报错） |
| Q-05 | 数据模型 | **新建 `admin_*` 表**（`admin_user/admin_role/admin_menu/admin_user_role/admin_role_menu`），Axon `database.Model` 雪花 ID，API 输出字符串 ID；新库迁移 + seed 初始超管（`admin`，初始密码默认 `admin123456`，可用 `AXON_ADMIN_INITIAL_PASSWORD` 覆盖） |

确认完成后进入门 3（设计与任务见下节）。

## 9. 设计（S1 登录闭环）

### 9.1 契约与错误码

- 接口前缀：`/admin/api`（Axon `router.Group("/admin/api")`）。
- 成功：`c.Success(data)` → HTTP 200 `{code:0,message:"success",data,request_id}`；无 data 时省略。
- 失败：使用 `axonhttp.Error`，前端按 `code` 与 `message` 判断；S1 使用：

| code | HTTP | 含义 | 使用场景 |
|---|---|---|---|
| 10000 | 500 | internal error | 未预期内部错误（底层错误仅日志） |
| 10001 | 422 | bad request / 校验失败 | 参数绑定/校验失败、改密旧密码错误、verify-password 密码错误 |
| 10002 | 401 | unauthorized | 未登录/令牌失效；登录用户名或密码错误；refresh 失效 |
| 10003 | 403 | forbidden | 无权限（`.Perm` 校验失败） |
| 10004 | 404 | not found | 资源不存在（S1 预留） |
| 10009 | 422 | 需要图形验证码 | 连续失败 ≥3 后未携带验证码 |
| 10010 | 422 | 图形验证码错误/过期 | Axon captcha Verify 失败（一次性消费） |
| 10011 | 429 | 登录锁定 | 连续失败 ≥5，锁 15 分钟 |
| 10016 | 403 | 账号停用 | 用户 `status != 'Y'` |

- 登录失败计数：缓存键 `admin:login:fail:<username>`（TTL 15m），锁定键 `admin:login:lock:<username>`（TTL 15m）；登录成功清空计数；验证码失败（10010）不增加失败计数。
- 前端适配（不改页面功能）：
  - `src/utils/http/index.ts`：成功分支对 JSON 信封补 `success = (typeof code === "number" ? code === 0 : existing)`；错误分支若 `error.response.data` 是带数字 `code` 的信封，归一化 `success=false`、补 `request_id`（缺失时取 `X-Request-Id`），执行与成功分支相同的 10002 登出判断（`/login` 除外，`/refresh` 强制 reload），然后 **resolve 该信封**（不 reject），其余网络/非信封错误保持 reject。
  - 请求拦截器把当前界面语言写入 `Accept-Language`（`i18n.global.locale`），让后端 `c.Lang()` 生成的动态菜单标题与界面语言一致（联调发现 Chromium 默认 en-US 会导致中文界面出现英文菜单标题）。
  - `isOk` 已兼容 `code===0`；`errText` 已读取 `message/data/request_id`；直接读 `res.success` 的调用点经拦截器归一化即可工作。
  - 静态托管：`vite.config.ts` 的 `build.outDir` 改为 `../../../public/manager`（Axon `serve` 的 `StaticHandler` 以 `[vite] public_dir=./public` 提供 `/manager/`）；dev 代理默认改为 `http://localhost:28080`（与 `config.toml` 端口一致）。删除旧 `internal/web/manager` 构建产物。

### 9.2 数据模型与迁移

迁移：`database/migrations/00001_create_admin_tables.sql`（goose Up/Down，表名单数，与 GORM SingularTable 一致）。

| 表 | 字段（关键） | 说明 |
|---|---|---|
| `admin_user` | `id BIGINT PK`（雪花）、`username` 唯一、`password_hash`、`nickname`、`avatar`、`email`、`mobile`、`status`（Y/N）、`last_login_at`（unix 秒）、`last_login_ip`、`created_at/updated_at/deleted_at` | 管理员账号；密码 bcrypt（Axon `crypt.HashPassword`） |
| `admin_role` | `id`、`name`、`code` 唯一、`status`、`remark`、时间戳/软删 | 角色；`code=admin` 视为超级管理员 |
| `admin_user_role` | `user_id`、`role_id`（联合 PK） | 用户-角色 |
| `admin_menu` | `id`、`pid`（0=根）、`name`、`title`、`title_i18n`（JSON 文本）、`type`（0=目录/1=菜单/2=按钮）、`icon`、`path`、`component`、`permission`、`sort`、`is_visible`（Y/N）、`status`（Y/N）、时间戳/软删 | 菜单与按钮权限 |
| `admin_role_menu` | `role_id`、`menu_id`（联合 PK） | 角色-菜单/按钮授权 |

- API 输出 ID 一律字符串（避免 JS 精度丢失）；入参对 `id/pid` 使用兼容字符串/数字的解析。
- 种子（`database/seeders/admin.go`，幂等）：角色 `admin`（超级管理员）；用户 `admin`（密码 `AXON_ADMIN_INITIAL_PASSWORD` 或默认 `admin123456`，bcrypt）；菜单种子：目录「系统管理」(`/system`, icon `ep:setting`, sort 2) → 菜单「菜单管理」(`/system/menu`, component `permission/menu/index`, permission `permission:menu:list`, sort 1) → 按钮 `permission:menu:add/edit/del`；授权 `admin` 角色全部菜单。
- 菜单种子使 S1 可通过 `GET auth/menus` 验证动态路由；`GET menu/list`（只读）支撑菜单页展示，CRUD 在 S2 补齐。

### 9.3 鉴权与权限

- `[jwt]` 保持默认 guard；新增 `[jwt.guards.admin]`（`secret="${ADMIN_JWT_SECRET}"`，`issuer="axon-admin"`，默认 `ttl=2h`/`refresh_ttl=720h`）；`.env` 与 `.env.example` 补该键。
- 后台路由：`group := r.Group("/admin/api")`；受保护路由 `.Auth().Guard("admin")`（Axon 原生返回 HTTP 401/`10002`），权限路由追加 `.Perm("permission:menu:list")` 等；公开 unsafe 路由（`POST auth/login`、`POST auth/refresh`）显式 `.NoCSRF()`。
- 目录隔离见 [`docs/architecture/project-structure.md`](../architecture/project-structure.md)：`internal/models`、`internal/repositories` 跨端共享；业务逻辑放 `internal/services/<domain>/`；管理后台 HTTP 入口与 DTO 放 `internal/handlers/admin/`（`auth_handler.go`/`menu_handler.go`/`shell_handler.go`）、`internal/requests/admin/`（`auth_request.go`/`menu_request.go`）；共享错误在 `internal/shared/`。
- `internal/services/rbac.PermissionService`（`internal/services/rbac/permission.go`，包装 `auth.RBACAuthorizer`，实现 `auth.ContextAuthorizer`）：在 `main.go` 通过 `bootstrap.Options.Authorizer` 注入（避免 Provider 期 `SetAuthorizer` 迁移限制），其 `Bind` 作为 Provider 绑定 `app.DB()/app.Cache()`；权限 provider：解析 `UserID` → `rbac.LoadAccess`（用户启用、角色 code、角色菜单权限）→ 超管返回 `["*"]`，否则返回权限码（含 `profile:update`/`profile:password`）。
- 分层遵循 Axon scaffold 与项目端/域隔离约定：公用模型/仓储在 `internal/models`、`internal/repositories`；共享服务在 `internal/services/{auth,rbac,menu,shell}`；管理端 handler/request 各为一个包（`internal/handlers/admin`、`internal/requests/admin`），包内按域拆 `*_handler.go`/`*_request.go` 文件；框架固定注册文件（seeders/providers 等）按 scaffold 位置。当前 `axon make service|handler|request` 不支持子目录，先由命令生成骨架再归档到目标位置（框架更新支持目录后改为原位生成）；`AdminServiceProvider`（`app/providers/provider_admin.go`，`axon make provider Admin` 生成）构造服务/handler 并调用 `app/routes/admin.go` 的 `RegisterAdmin(r, handlers)` 挂载路由（handler 依赖 Application 级服务，按 Provider 模式注入）；`routes.Register(r)` 签名保持模板约定。
- 权限缓存：RBACAuthorizer 缓存 5m；菜单/角色变更接口（S2 起）完成后调用 `InvalidateAll()`；登录/用户信息直接读 DB。
- 登录/刷新/登出：`app.JWT().Get("admin")`；登录 `Sign(&support.Identity{UserID, Roles})`；刷新 `Refresh(refreshToken)` 并 `Parse(newAccess)` 取 `expires`（RFC3339）；登出 `RevokeAll(userID)`；修改密码后 `RevokeAll(userID)`；停用/不存在用户在登录与刷新时拒绝。

### 9.4 S1 接口清单

| 方法 | 路径（前缀 `/admin/api`） | 鉴权 | 权限 | 说明 |
|---|---|---|---|---|
| GET | `brand` | 无 | - | 公开品牌配置（BrandVO 默认值） |
| POST | `auth/login` | 无（NoCSRF） | - | 密码登录 + 验证码挑战 + 2FA 中间态预留（当期不触发） |
| GET | `auth/captcha` | 无 | - | `{captcha_id,captcha_image,captcha_enabled}` |
| POST | `auth/refresh` | 无（NoCSRF） | - | `{refreshToken}` → 新 token 对 + `expires` |
| POST | `auth/logout` | admin | - | 吊销当前用户全部 refresh 家族 |
| GET | `auth/userinfo` | admin | - | 当前用户身份/角色/权限 |
| GET | `auth/menus` | admin | - | 动态路由树（按用户权限过滤启用菜单） |
| GET | `menu/list[?id=]` | admin | `permission:menu:list` | 菜单树（含按钮/停用，菜单页只读展示） |
| GET | `auth/profile` | admin | - | 个人资料（含 `login_at`/`login_ip`） |
| POST | `auth/profile` | admin | - | 更新 `nickname/avatar/email/mobile` |
| POST | `auth/change-password` | admin | - | 校验旧密码，更新密码并吊销 refresh |
| POST | `auth/verify-password` | admin | - | 锁屏解锁校验（不签发 token） |
| GET | `auth/2fa/status` | admin | - | 返回未启用状态 `{enabled:false,pending:false,bound_at:0,recovery_codes_left:0}` |
| GET | `auth/trusted-devices` | admin | - | 返回 `[]`（受信设备后续切片） |
| GET | `dashboard/overview` | admin | - | 用户统计 + 14 日趋势；未建域指标为 0；`latest_logs: []` |
| GET | `notify/unread` | admin | - | `{count:0}`（通知域后续切片） |
| GET | `notify/list` | admin | - | `{items:[],total:0,unread:0}` |
| POST | `notify/read` | admin | - | 空实现成功（通知域后续切片） |

启动/构建：`config.toml` 端口保持 `28080`；`pnpm build:manager` 输出 `public/manager/`；`go run . serve` 同时提供静态页面与 `/admin/api`。

### 9.5 失败与降级

- 缓存不可用：JWT refresh 与验证码依赖 cache；失败返回 5xx/业务失败，不放行。
- 账号停用/删除：登录返回 10016/10002；已有 access token 由 `.Auth()` 解析后接口内 `LoadAccess` 校验停用（S1 的 userinfo/profile/menus 等均读 DB 校验）。
- 未授权/越权：Axon `.Auth()` 401 + `10002`、`.Perm()` 403 + `10003`，前端拦截器按契约处理。
- 静态产物缺失：服务仍启动，`/manager/` 404，需先构建。

## 10. 开发任务（S1）

| 编号 | 行为切片 | 主要文件 | 依赖 | 验收线 | 状态 |
|---|---|---|---|---|---|
| T1 | 数据模型与初始化（管理员/角色/菜单表 + seed 超管与种子菜单） | `database/migrations/00001_create_admin_tables.sql`、`internal/models/admin_*.go`、`internal/repositories/admin_*.go`、`database/seeders/admin.go` | 无 | 干净库 `go run . migrate && go run . seed` 成功；重复 `seed` 幂等；查询可见 admin 用户/角色/菜单 | 已完成（2026-12-18） |
| T2 | 静态托管与前端构建对齐 | `resources/apps/manager/vite.config.ts`、`public/manager/` | 无 | `pnpm build:manager` 成功且产物在 `public/manager`；`go run . serve` 后 `curl -I /manager/`、`/manager/logo.webp`、任意静态 JS 返回 200 | 已完成（2026-12-18） |
| T3 | 前端契约重新接入（Axon 信封/HTTP 错误归一化） | `resources/apps/manager/src/utils/http/index.ts` | T2 | `pnpm -F manager typecheck` 通过；前端调用 Axon 信封（成功/401/422/403）走统一业务结果与 10002 登出路径 | 已完成（2026-12-18） |
| T4 | 管理后台认证接口（admin guard + 登录/验证码/刷新/登出/资料/改密/校验） | `internal/services/auth/service.go`、`internal/services/rbac/permission.go`、`internal/handlers/admin/auth_handler.go`、`internal/requests/admin/auth_request.go`、`internal/shared/errors.go`、`app/providers/provider_admin.go`、`app/routes/admin.go`、`main.go`、`config.toml`、`.env`/`.env.example` | T1 | `curl` 验证：无 token 受保护接口 401/10002；登录成功返回完整字段；错误密码 10002；失败 3 次要求验证码（10009）、错码 10010、5 次锁定 10011；refresh 轮换成功且旧 refresh 失效；logout 后 refresh 失效；profile 更新/改密/verify-password 生效 | 已完成（2026-12-18） |
| T5 | RBAC Authorizer + 动态菜单与壳数据接口 | `internal/services/{menu,shell}/service.go`、`internal/services/rbac/{access,access_test}.go`、`internal/services/menu/service_test.go`、`internal/handlers/admin/{menu,shell}_handler.go`、`internal/models/admin_*.go`、`internal/repositories/admin_*.go` | T4 | 带 token：`auth/userinfo`/`auth/menus`/`menu/list`/`dashboard/overview`/`notify/*` 返回契约数据；超管 `permissions=["*:*:*"]`；无权限角色调 `menu/list` 返回 10003；`go test ./...` 通过 | 已完成（2026-12-18） |
| T6 | 端到端浏览器验收 + 文档回填 | 前端构建产物、`docs/` | T2–T5 | 浏览器打开 `/manager/` 登录进入后台：侧边栏显示「系统管理 → 菜单管理」、欢迎页数据加载、刷新保持会话、登出回登录页；回填 AC 表实际结果与索引 | 已完成（2026-12-18） |

## 11. S2 菜单管理 CRUD（已实现）

### 11.1 设计

- 接口（均在 `/admin/api`，`.Auth().Guard("admin")`）：
  - `GET /menu/detail?id=`（`permission:menu:list`）
  - `POST /menu/create`（`permission:menu:add`）
  - `POST /menu/update`（`permission:menu:edit`）
  - `POST /menu/delete?id=`（`permission:menu:del`）
- 请求 DTO：`internal/requests/admin/menu_request.go`（`FlexID` 兼容字符串/数字/null 的 `id`/`pid`；`title_i18n` 为语言→标题 map）。
- 服务：`internal/services/menu/service.go`
  - 校验：`name`/`title` 必填（≤64）；`type ∈ {0,1,2}`；非按钮必须填 `path`；按钮必须填 `permission`；`sort 0..999`；`is_visible/status ∈ {Y,N}`（缺省 Y）；`title_i18n` 去空、值 ≤128。
  - 约束：`name` 唯一（软删记录不占名）；父级必须存在且不能是按钮；编辑时禁止把父级指向自身或后代；有子菜单不能改为按钮；有子菜单不能删除。
  - 接口权限保护：删除/修改权限码时检查 `app.Router().Routes()` 的 `.Perm(...)` 声明；仍被路由引用的权限码拒绝删除/改名。
  - 删除：事务内删除 `admin_role_menu` 关联并软删菜单；创建/更新/删除后调用 `Authorizer.InvalidateAll()` 清 RBAC 权限缓存。
- Handler/路由：`internal/handlers/admin/menu_handler.go`、`app/routes/admin.go`。
- 测试：`internal/services/menu/service_test.go` 增加 `normalizeSaveInput` 校验用例。

### 11.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T7 | 菜单 CRUD 请求 DTO + handler + 路由权限 | `internal/requests/admin/menu_request.go`、`internal/handlers/admin/menu_handler.go`、`app/routes/admin.go` | `routes:list` 显示 5 条 `/admin/api/menu/*` 路由及对应 `permission:menu:*`；`go build ./...` 通过 | 已完成（2026-12-18） |
| T8 | 菜单 CRUD 服务、约束保护与权限缓存失效 | `internal/services/menu/service.go`、`internal/services/menu/service_test.go` | 目录/菜单/按钮可增改删；重复名/环/子菜单/引用权限保护生效；菜单变更后 `PermissionService.InvalidateAll` 生效 | 已完成（2026-12-18） |
| T9 | S2 接口与浏览器验收 + 文档回填 | `docs/product/admin-backend-integration.md` | AC-07 证据回填；测试数据清理；`go test ./...` 通过 | 已完成（2026-12-18） |

## 12. S3 用户/角色/组织管理（已实现）

### 12.1 设计
- 迁移 `database/migrations/20261218134744190_create_admin_org_rbac.sql`：`admin_user.expires_at`、`admin_role.data_scope`，新增 `admin_dept`、`admin_post`、`admin_role_dept`、`admin_user_dept`（`sort` 记主部门顺序）、`admin_user_post`、`admin_user_extra_permission`。
- 共享模型/仓储：`internal/models/admin_{dept,post,role_dept,user_dept,user_post,user_extra_permission}.go` 与对应 `internal/repositories/`；`AdminUser` 增加 `expires_at`，`AdminRole` 增加 `data_scope`。
- 业务服务（按域）：`internal/services/user/service.go`（列表/筛选/导出/CRUD/kick/reset-2fa/临时权限）、`role/service.go`、`dept/service.go`、`post/service.go`；会话在线标记与过期/临时权限解析接入 `internal/services/rbac/{session,access,permission}.go`（登录/刷新续期在线标记，登出/改密/踢下线/收回临时权限清除标记并吊销 refresh）。
- 请求/handler/路由：`internal/requests/admin/{user,role,dept,post}_request.go`、`internal/handlers/admin/{user,role,dept,post}_handler.go`、`app/routes/admin.go`、`app/providers/provider_admin.go`。
- 接口与权限：用户列表/导出版权按 `permission:user:{list,export,add,edit,delete,kick,reset2fa,assignPermission}`；角色按 `permission:role:{list,add,edit,delete,assignPermission}`；部门按 `permission:dept:{create,update,delete}`；岗位按 `permission:post:{create,update,delete}`；`role/all`、`org/dept/tree`、`org/post/list` 为登录可用的查询接口。
- 约束：用户名/角色标识/岗位编码唯一；部门同级名称唯一、仅空部门可删；已分配用户的岗位/角色不可删；内置 `admin` 角色不可删/停用/改标识，内置 `admin` 账号不可删，当前账号不可停用/删除；临时账号到期后登录返回 `10016`、已登录会话下一次请求返回 `10002`；临时权限仅可授予启用按钮（`type=2`），支持 `expires_at=0` 永久与到期自动失效；授权/角色/用户变更调用 `PermissionService.InvalidateAll`；导出 xlsx 使用标准库生成。
- 前端种子菜单：新增「组织架构」「角色管理」「岗位管理」及对应按钮权限（共 25 条菜单/按钮），菜单组件路径对齐 `permission/{org,role,post}/index`。

### 12.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T10 | S3 迁移、共享模型与仓储 | `database/migrations/20261218134744190_create_admin_org_rbac.sql`、`internal/models/admin_*.go`、`internal/repositories/admin_*.go` | `go run . migrate` 成功；`go run . seed` 幂等新增菜单/按钮（25 条） | 已完成（2026-12-18） |
| T11 | 用户/角色/部门/岗位服务与会话/临时权限 | `internal/services/{user,role,dept,post,rbac,auth}/` | 服务层校验、关联事务、在线标记、到期失效、临时权限与缓存失效生效；单元测试通过 | 已完成（2026-12-18） |
| T12 | S3 请求 DTO、handler、路由、Provider 与种子 | `internal/requests/admin/*_request.go`、`internal/handlers/admin/*_handler.go`、`app/routes/admin.go`、`app/providers/provider_admin.go`、`database/seeders/admin.go` | `routes:list` 显示用户/角色/部门/岗位路由与权限；前端菜单可见且页面可加载 | 已完成（2026-12-18） |
| T13 | S3 接口/浏览器验收与文档回填 | `docs/product/admin-backend-integration.md` | AC-09 证据回填；测试数据清理；`go build ./...`、`go test ./...` 通过 | 已完成（2026-12-18） |

## 13. S4 字典 / 站点设置 / 客户端配置（已实现）

### 13.1 设计与实现

- 迁移：`database/migrations/20261218135911716_create_dict_sysconfig.sql` 新增 `sys_dict_type`、`sys_dict_item`、`sys_config`（`config_key/config_value/value_type/client_visible/name/remark` 等）。
- 共享层：`internal/models/{sys_dict_type,sys_dict_item,sys_config}.go`、`internal/repositories/sys_{dict_type,dict_item,config}.go`；`internal/shared/xlsx` 提供无第三方依赖的 xlsx 生成/读取（用户导出复用）。
- 字典域：`internal/services/dict/service.go`、`internal/handlers/admin/dict_handler.go`、`internal/requests/admin/dict_request.go`
  - 接口：`GET /dict/type/list|all`、`POST /dict/type/{create,update,delete}`、`GET /dict/item/list|template`、`POST /dict/item/{create,update,delete,import}`。
  - 规则：`type_key` 格式 `^[a-z][a-z0-9_]{0,63}$` 且唯一；条目 `item_value` 同类型下唯一；存在条目的类型禁止删除；类型标识/所属类型不可修改；`name_i18n`/`label_i18n` 存 JSON 文本，输出 object；模板列：字典标签/English/한국어/字典值/排序/状态/备注；导入按行校验并返回 `{total,success,errors:[{row,reason}]}`。
  - 权限：页面菜单 `dict:type:list`（覆盖 list/all/item list）；按钮 `dict:type:{add,edit,delete}`、`dict:item:{add,edit,delete,import}`。
- 站点域：`internal/services/site/service.go`、`internal/handlers/admin/site_handler.go`、`internal/requests/admin/site_request.go`
  - `GET /brand` 公开、`POST /brand`（`brand:save`）；`GET|POST /site/security`（写 `site:security:save`）；`GET|POST /site/storage`（写 `site:storage:save`）。
  - 设置均落 `sys_config`（`brand.*`、`security.*`、`storage.*` 键，含类型与名称元数据，默认 `client_visible=N`）；品牌空值保持空串由前端回退内置默认，`logo_url` 由附件域解析（S5 已接入）。
  - 安全策略生效：`captcha_enabled` 控制验证码生成与登录挑战；`password_min_length`/`password_require_complexity` 用于改密与用户创建/更新；`single_session` 登录时吊销旧 refresh token 并写入会话 nonce（嵌入 token Roles 标记），旧 access token 在受保护接口立即 401/`10002`；`totp_*`/`risk_*` 先持久化，供后续 2FA/风控切片使用。
  - 存储策略持久化并在管理端可读写；上传链路强制校验已在 S5 附件上传服务接入。
- 客户端配置域：`internal/services/clientconfig/service.go`、`internal/handlers/admin/client_config_handler.go`、`internal/requests/admin/client_config_request.go`、`internal/services/sysconfig/service.go`
  - 接口：`GET /clientconfig/list`（`clientconfig:list`）、`GET /clientconfig/candidates`（`clientconfig:add|clientconfig:edit`）、`POST /clientconfig/{publish,save,delete}`（`clientconfig:add` / `add|edit` / `clientconfig:remove`）。
  - `sysconfig.IsSensitiveKey`：键含 `debug/secret/token/password/passwd/private/credential/salt` 或 `_key`/`.key` 等为敏感键，禁止下发且不出现在候选；候选仅返回未下发非敏感键元数据（`config_value=""`、`value_hidden=true`）。
  - 类型校验：`string`≤512 字符、`bool` Y/N（空归 Y）、`int` 十进制、`json` 合法并压缩、`image/file` 空或附件 UUID；移除下发仅置 `client_visible=N` 保留值；列表响应为 image/file 值解析附件访问 URL（S5 已接入）。
- 种子：`database/seeders/admin.go` 新增「数据字典」「站点设置」「客户端配置」3 个页面菜单与 13 个按钮权限，菜单/授权总数 41。
- 前端：菜单页/字典页/站点设置页/客户端配置页均为已有页面，后端接口与权限码对齐，无前端改动。

### 13.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T14 | S4 迁移、共享模型/仓储与 xlsx 工具 | `database/migrations/20261218135911716_create_dict_sysconfig.sql`、`internal/models/sys_*.go`、`internal/repositories/sys_*.go`、`internal/shared/xlsx/xlsx.go` | `go run . migrate` 成功；xlsx 生成/读取单测通过 | 已完成（2026-12-18） |
| T15 | 字典类型/条目 CRUD、模板与导入 | `internal/services/dict/`、`internal/handlers/admin/dict_handler.go`、`internal/requests/admin/dict_request.go` | 类型/条目 CRUD 与约束生效；模板可下载、导入返回行级结果 | 已完成（2026-12-18） |
| T16 | 站点品牌/安全/存储与客户端配置、策略接入 | `internal/services/{site,clientconfig,sysconfig}/`、`internal/services/auth/service.go`、`internal/services/user/*.go`、`app/routes/admin.go`、`app/providers/provider_admin.go` | 品牌/安全/存储持久化并生效；密码策略/验证码开关/单点登录生效；客户端配置下发/移除与敏感键保护生效 | 已完成（2026-12-18） |
| T17 | S4 种子、单测、接口/浏览器验收与文档回填 | `database/seeders/admin.go`、`docs/product/admin-backend-integration.md` | `routes:list` 路由/权限完整；浏览器三页加载正常；AC-10 回填；测试数据清理 | 已完成（2026-12-18） |

## 14. S5 附件 / 文件管理（已实现）

### 14.1 设计与实现

- 迁移：`database/migrations/20261218140901612_create_attachments.sql` 新增 `sys_attachment`（UUID 主键、软删回收站、名称/模块/存储/对象 key/内容 sha256/大小/扩展名/可见性/来源/上传人/图片宽高/thumb_key/preview_key）。
- 共享层：`internal/models/sys_attachment.go`（`database.UUIDModel`）、`internal/repositories/sys_attachment.go`。
- 附件域：`internal/services/attachment/{service,upload,image,errors,service_test}.go`、`internal/handlers/admin/attachment_handler.go`、`internal/requests/admin/attachment_request.go`
  - 上传：`POST /attachment/upload`（multipart + query `module`）；`POST /attachment/chunk`、`/chunk/merge`、`/chunk/abort` 分片会话（缓存会话 TTL 2h + 本地 `storage/tmp/chunks` 临时分片）；`POST /attachment/direct/init` 按同模块 sha256 秒传复用或返回 `proxy`；`direct/complete|abort` 兼容桩。
  - 策略：`GET /attachment/upload-config` 返回 `max_size/chunk_size/max_chunks/allowed_types/direct_upload`；单文件上限默认 512MB、分片默认 8MB（并受 `server.max_body_bytes` 限制，`config.toml` 调至 64MB 以容纳 8MB 分片）；`storage.allowed_types` 白名单 + 永久危险后缀黑名单；内容魔数校验（jpg/png/gif/webp/bmp/ico/pdf/zip-office/mp4/webm/avi/flv/gz/7z/rar）；按账号每分钟请求限流与每日上传字节配额；错误码 20401-20408 与前端 `upload.ts` 对齐。
  - 存储路径：`<module>/YYYYMMDD/<md5><ext>`（空模块为 `YYYYMMDD/...`），本机磁盘通过 Axon `Filesystem` 写入 `./storage/objects`；图片记录宽高，`storage.image_enabled` 时对 jpg/png 生成 `<md5>_thumb`（长边默认 320）与 `<md5>_preview`（1280，只缩不放）。
  - 管理：`GET /attachment/page`（关键字/模块/存储/来源/媒体类型/回收站/时间范围，倒序分页）、`GET /attachment/modules`、`GET /attachment/url?id=`、`POST /attachment/delete`（软删入回收站）、`POST /attachment/restore`、`POST /attachment/purge`（删对象+物理删记录）、`GET /attachment/export`（xlsx）；权限：页面 `attachment:list`，按钮 `attachment:export`、`attachment:attachment:delete`、`attachment:restore`、`attachment:purge`；上传/字典查询/文件读取仅需登录。
- 文件访问：`app/routes/files.go` 注册公开 `GET /storage/:id/:name` 与私有签名 `GET /files/:id?exp=&sig=&variant=`；私有附件生成 30 分钟 HMAC 签名 URL（HMAC-SHA256 使用 `app.key`，签名覆盖 `id|variant|exp`），`/storage` 路径拒绝私有记录；文件服务支持 HTTP Range（`http.ServeContent`）与 `nosniff`。
- 跨域联动：站点品牌 `logo` 校验附件并解析 `logo_url`；客户端配置 `image/file` 列表值解析附件 URL；工作台 `attachments.total/total_size` 读取真实附件统计；素材选择器/上传组件（`ReAssetPicker`/`ReUpload`）可直接工作。
- 种子：`database/seeders/admin.go` 新增「附件管理」菜单与 4 个按钮权限，菜单/授权总数 46。

### 14.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T18 | S5 迁移、UUID 模型、仓储与文件服务路由 | `database/migrations/20261218140901612_create_attachments.sql`、`internal/models/sys_attachment.go`、`internal/repositories/sys_attachment.go`、`app/routes/files.go` | `go run . migrate` 成功；`/storage/:id/:name` 与 `/files/:id` 可访问 | 已完成（2026-12-18） |
| T19 | 上传/分片/秒传/策略校验/图片变体 | `internal/services/attachment/{service,upload,image,errors}.go` | 单文件/分片 sha256 一致；秒传复用；类型/大小/内容/限流/配额错误码生效；缩略图与预览图生成 | 已完成（2026-12-18） |
| T20 | 附件管理接口、导出、种子与跨域联动 | `internal/handlers/admin/attachment_handler.go`、`internal/requests/admin/attachment_request.go`、`internal/services/{site,clientconfig,shell}/service.go`、`database/seeders/admin.go` | 分页/模块/回收站/恢复/彻底删除/导出与权限生效；品牌/客户端配置 URL 与工作台统计联动 | 已完成（2026-12-18） |
| T21 | S5 单测、接口/浏览器验收与文档回填 | `internal/services/attachment/service_test.go`、`docs/product/admin-backend-integration.md` | `go test ./...` 通过；附件页/ReAssetPicker UI 上传验收；测试数据清理 | 已完成（2026-12-18） |

## 15. S6 存储渠道管理（已实现）

### 15.1 设计与实现

- 迁移:`database/migrations/20261218141913699_add_storage_channels.sql` 新增 `sys_storage_channel` 并给 `sys_attachment` 增加 `channel_id`;模型 `internal/models/sys_storage_channel.go`、仓储 `internal/repositories/sys_storage_channel.go`,附件模型增加 `ChannelId`。
- 存储域:`internal/services/storage/service.go`(渠道 CRUD、默认渠道切换/自动提升、连通性测试、Axon Filesystem 动态驱动映射)。凭据用 `app.Cipher().Encrypt` 落库、列表 `secret_key` 恒遮蔽为 `********`;更新留空保留原密文,切换驱动必须重填。
- 驱动映射:`local` 复用应用默认本地盘;`qiniu`→`kodo`;`oss`→`oss`(Endpoint 缺省由 Region 推导);`cos`→`cos`;`minio`→`s3`(解析 `http://`/`https://` 得 TLS 与 host,默认 region=us-east-1)。
- 默认渠道规则:首个启用渠道自动成为默认;`set-default` 仅允许启用渠道;默认渠道不可停用/取消默认/在无其它启用渠道时删除;删除默认渠道自动提升下一个启用渠道;删除为软删,历史附件仍可按 `channel_id`(含已删渠道)解析访问。
- 附件联动:`internal/services/attachment/{service,upload,image}.go` 上传按默认渠道选择存储驱动;附件记录 `storage=驱动代码`、`channel_id`、`private_bucket=true` 时 `visibility=private`;本机/云渠道公开 URL 分别为 `/storage/<id>/<name>` 与 `<base_url>/<key>`;私有云优先渠道 `SignedURL(30m)`,失败回退 `/files/<id>` HMAC 签名代理;缩略图/预览图写入同一渠道。
- HTTP:`internal/handlers/admin/storage_channel_handler.go`、`internal/requests/admin/storage_channel_request.go`;路由 `/storage/channel/{list,create,update,delete,set-default,test}` 权限 `storage:channel:{list,add,edit,delete,setDefault}`,测试复用 `edit`;`delete` 使用 `?id=`。
- 种子:`database/seeders/admin.go` 首次种子创建默认「本地存储」渠道(驱动 local);新增「存储渠道」菜单与 4 个按钮,菜单/授权总数 51。

### 15.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T22 | S6 迁移、渠道模型/仓储与默认本地渠道种子 | `database/migrations/20261218141913699_add_storage_channels.sql`、`internal/models/{sys_storage_channel,sys_attachment}.go`、`internal/repositories/sys_storage_channel.go`、`database/seeders/admin.go` | migrate 成功;seed 后渠道 1 个为本地默认、菜单 51 | 已完成（2026-12-18） |
| T23 | 存储渠道服务/凭据加密/默认切换/连通性测试/接口权限 | `internal/services/storage/service.go`、`internal/handlers/admin/storage_channel_handler.go`、`internal/requests/admin/storage_channel_request.go`、`app/routes/admin.go`、`app/providers/provider_admin.go` | CRUD、校验、密钥加密脱敏、默认规则、测试接口与权限生效 | 已完成（2026-12-18） |
| T24 | 附件上传接入默认渠道与历史渠道访问 | `internal/services/attachment/{service,upload,image}.go` | 上传记录 `channel_id`/`storage`;私有渠道 `visibility=private`;删除渠道后历史附件仍可访问 | 已完成（2026-12-18） |
| T25 | S6 单测、接口/浏览器验收与文档回填 | `internal/services/storage/service_test.go`、`docs/product/admin-backend-integration.md` | `go test ./...` 通过;渠道页加载/测试/新增 UI 验收;测试数据清理 | 已完成（2026-12-18） |

## 16. S7 通知 / 审计 / 监控（已实现）

### 16.1 设计与实现

- 迁移:`database/migrations/20261218143010449_create_notify_audit.sql` 新增 `admin_audit_log`、`sys_notify`、`sys_notify_read`;模型/仓储 `internal/models/{admin_audit_log,sys_notify,sys_notify_read}.go`、`internal/repositories/admin_audit_log.go`、`sys_notify*.go`。
- 可观测性:流量指标在 `internal/observability/traffic.go`;审计/流量中间件在独立包 `app/middleware/middleware_observability.go`(`package middleware`,`ObservabilityMiddleware()`),通过 `app/middleware.go` 无参 `Middleware()` 切片注册(由 `RouteServiceProvider` 注入),DB/配置从请求上下文 `support.DBKey` 获取。全站请求采集 QPS 60 秒窗口、2xx/3xx/4xx/5xx、p50/p95/p99、慢请求(≥500ms)与 5xx 样本;管理后台 `/admin/api/*` 写请求与登录请求落审计日志,JSON 请求/响应体脱敏(密码/secret/token/private_key → `***`),认证接口响应体不采集,UA 解析浏览器/OS、内网 IP 标记「局域网」、响应信封 code 记为 `resp_code`。
- 通知域:`internal/services/notify/service.go`、`internal/handlers/admin/notify_handler.go`、`internal/requests/admin/notify_request.go`;路由 `/notify/{list,unread,read}`(铃铛,仅登录)、`/notify/page`(notify:view)、`/notify/create`(notify:create)、`/notify/alert` GET(notify:view)/POST(notify:alert:save)。支持全员广播、分页、未读数、单条/全部已读(`sys_notify_read` 幂等写入)、`Idempotency-Key` 10 分钟幂等;列表返回 `created_by`;告警设置存 `sys_config`(`notify.alert.*`),`webhook_secret` 用 `app.Cipher()` 加密且只回显 `webhook_secret_set`;发布通知达到最低级别时异步发送 Webhook(`X-Axon-Event: notify.alert`,HMAC-SHA256 `X-Axon-Signature: sha256=...`)与邮件(通过 Axon Mailer)。
- 审计域:`internal/services/audit/service.go`、`internal/handlers/admin/audit_handler.go`;路由 `/audit/log/page`、`/audit/log/modules`(audit:log:list|audit:login:list)、`/audit/log/export`(audit:log:export)、`/audit/log/login/export`(audit:login:export,强制 module=auth + path=/admin/api/auth/login)。筛选支持 module/username/action/success/path/start_at/end_at;导出 xlsx 复用 `internal/shared/xlsx`。
- 监控域:`internal/services/monitor/{service,system}.go`、`internal/handlers/admin/monitor_handler.go`、`internal/requests/admin/monitor_request.go`;路由:
  - `/monitor/info`、`/monitor/mysql/slow`(`monitor:info:list`)
  - `/monitor/redis/{keys,overview}`(`monitor:cache:list`)、`/monitor/redis/keys/delete`(`monitor:cache:delete`,落审计)
  - `/monitor/logs`(`monitor:log:list`)、`/monitor/logs/{tail,download}`(`monitor:log:view`,文件名仅允许日志目录内 basename,`.gz` 仅下载)
  - `/monitor/info` 汇总 health(db/redis/memory/disk/heap/pool/http5xx)、app、system(主机名/平台/CPU/负载/内存/swap/磁盘/容器检测,Linux 读 `/proc`,`darwin` 读 sysctl/vm_stat/Statfs)、runtime(Go 堆/GC/goroutine/GOMEMLIMIT)、db 连接池、MySQL 版本/全局状态/缓冲池命中、Redis INFO/DBSIZE/自有键、traffic、ops(在线会话/锁定账号/24h 审计/附件统计)、process 趋势采样(10s 间隔保留 60 点)。
  - Redis 缓存接口按 Axon Cache 固定前缀 `axon:cache:` 扫描,对外返回逻辑键;overview 下发前缀分布(含前后端预设 14 项)。日志目录取 `[log.file].path` 所在目录。
- 工作台:`internal/services/shell/service.go` 总览回填审计今日/昨日/失败数、14 日审计趋势与最近 5 条操作日志;删除原通知空桩接口。
- 种子:`database/seeders/admin.go` 新增根目录「审计日志」「系统监控」及子页/按钮与系统管理下「通知中心」;权限 `notify:view/create/alert:save`、`audit:log:list/export`、`audit:login:list/export`、`monitor:info:list`、`monitor:cache:list/delete`、`monitor:log:list/view`;菜单/授权总数 65。

### 16.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T26 | S7 迁移与共享模型/仓储 | `database/migrations/20261218143010449_create_notify_audit.sql`、`internal/models/{admin_audit_log,sys_notify,sys_notify_read}.go`、`internal/repositories/*` | `go run . migrate` 成功;seed 后菜单/授权 65 | 已完成（2026-12-18） |
| T27 | 请求流量采集与审计中间件 | `internal/observability/traffic.go`、`app/middleware/middleware_observability.go`、`app/middleware.go`、`app/providers/provider_routes.go` | 写请求/登录落审计并脱敏;流量/延迟/状态码/慢请求样本采集 | 已完成（2026-12-18） |
| T28 | 通知中心与告警外发 | `internal/services/notify/service.go`、`internal/handlers/admin/notify_handler.go`、`internal/requests/admin/notify_request.go`、`app/routes/admin.go`、`app/providers/provider_admin.go` | 广播/分页/未读/已读/幂等;告警设置加密脱敏;Webhook 签名与邮件触发 | 已完成（2026-12-18） |
| T29 | 审计查询导出、监控运行信息/缓存/慢查询/日志与工作台联动 | `internal/services/{audit,monitor,shell}/`、`internal/handlers/admin/{audit,monitor}_handler.go`、`database/seeders/admin.go` | 日志筛选/导出、监控各接口与工作台审计统计生效;权限/种子完整 | 已完成（2026-12-18） |
| T30 | S7 单测、接口/浏览器验收与文档回填 | `app/middleware/*_test.go`、`internal/observability/traffic_test.go`、`internal/services/{notify,monitor}/*_test.go`、`docs/product/admin-backend-integration.md` | `go test ./...` 通过;通知/审计/监控页面浏览器验收;测试数据清理 | 已完成（2026-12-18） |

## 17. S8 定时任务 / 队列 / 邮件 / 短信（已实现）

### 17.1 设计与实现

- 迁移:`database/migrations/20261218144016471_create_s8_ops.sql` 新增 `admin_cron_task`、`admin_cron_log`、`sys_email_channel/template/log`、`sys_sms_channel/template/log`;模型/仓储对应 `internal/models/*`、`internal/repositories/*`。
- 定时任务:`internal/services/cron/{service,types,task,validate,execute,log}.go` + `internal/handlers/admin/cron_handler.go`、`internal/requests/admin/cron_request.go`。`CronServiceProvider` 向 Axon 调度器注册 `@every 1s` 的 `admin-cron-dispatcher`;调度器按 `status=Y AND next_run_at<=now` 查询到期任务并用条件 UPDATE 原子认领、计算下次执行时间。表达式支持 5/6 段(5 段自动补秒 0)与 `@every`;`http` 执行器支持方法/JSON 请求头/请求体/超时,2xx 成功其余失败;`internal` 执行内置动作(`system.cleanup_temp`、`system.queue_cleanup_temp`);手动执行同步写日志并更新 `last_run_at/last_result/last_error`;删除任务保留日志。
- 队列:`app/providers/provider_jobs.go` 的 `JobServiceProvider` 显式注册 `internal/jobs` 队列处理器;内置主题 `system.cleanup_temp` 由 `worker` 消费(清理 `storage/tmp` 超过 24h 文件,实现复用 `internal/shared/cleanup`);cron 动作 `system.queue_cleanup_temp` 通过 `app.Queue().Publish` 投递;`go run . worker` 按 `internal/jobs.Snapshot()` 消费主题(Redis Streams 配置)。
- 邮件:`internal/services/email/service.go` + `internal/handlers/admin/email_handler.go`、`internal/requests/admin/email_request.go`。渠道密码 Cipher 加密、列表脱敏为 `********`、更新留空保留;默认渠道规则(首个启用自动默认、默认不可停用/删除、删除默认自动提升);驱动支持 `smtp`(Axon mail SMTP,ssl=隐式 TLS,tls=STARTTLS)与 `mock`;模版保存自动提取 `{{var}}` 生成 `params_json`,支持渲染预览、测试发送并写 `sys_email_log`,日志支持渠道/场景/收件人筛选。
- 短信:`internal/services/sms/service.go` + `internal/handlers/admin/sms_handler.go`、`internal/requests/admin/sms_request.go`。渠道支持 `aliyun/tencent/mock`,密钥加密脱敏,默认渠道规则同邮件;模版绑定渠道与厂商模版 ID,`params_json` 校验规范化;测试发送经 Axon sms 驱动或 mock 写 `sys_sms_log`;存在模版的渠道禁止删除。
- 权限与页面:`cron:task:{list,add,edit,delete,toggle,run}`、`cron:log:list`、`email:channel:{list,add,edit,delete,setDefault}`、`email:template:{list,add,edit,delete,testSend}`、`email:log:list`、`sms:channel:{list,add,edit,delete,setDefault}`、`sms:template:{list,add,edit,delete,testSend}`、`sms:log:list`;种子新增「定时任务」「邮件管理」「短信管理」根目录与 8 个页面/21 个按钮,菜单/授权总数 97。监控 ops 已接入 cron 启用数/最近失败/24h 失败统计。

### 17.2 任务

| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T31 | S8 迁移、模型与仓储 | `database/migrations/20261218144016471_create_s8_ops.sql`、`internal/models/{admin_cron_*,email_*,sms_*}.go`、`internal/repositories/*` | `go run . migrate` 成功,8 张表可用 | 已完成（2026-12-18） |
| T32 | 定时任务服务、调度器接入、HTTP/内置执行与日志 | `internal/services/cron/{service,types,task,validate,execute,log}.go`、`internal/handlers/admin/cron_handler.go`、`internal/requests/admin/cron_request.go`、`app/providers/provider_cron.go`、`app/routes/admin.go` | 表达式校验/调度认领/手动执行/失败日志/权限生效 | 已完成（2026-12-18） |
| T33 | 队列任务处理器与 worker 联动 | `internal/jobs/cleanup.go`、`app/providers/provider_jobs.go`、`internal/shared/cleanup/cleanup.go`、`internal/services/cron/{service,types,task,validate,execute,log}.go` | worker 消费 `system.cleanup_temp`;cron 投递动作清理旧临时文件 | 已完成（2026-12-18） |
| T34 | 邮件/短信渠道、模版、预览/测试发送与日志 | `internal/services/{email,sms}/service.go`、`internal/handlers/admin/{email,sms}_handler.go`、`internal/requests/admin/{email,sms}_request.go` | 渠道密钥脱敏/默认规则、模版校验、mock 发送与失败日志、删除保护 | 已完成（2026-12-18） |
| T35 | S8 种子、单测、接口/浏览器验收与文档回填 | `database/seeders/admin.go`、`internal/services/{cron,email,sms}/*_test.go`、`internal/shared/cleanup/cleanup_test.go`、`docs/product/admin-backend-integration.md` | `go test ./...` 通过;8 个页面浏览器加载正常;测试数据清理 | 已完成（2026-12-18） |

## 18. S9 三方登录 / 支付渠道（已实现）

### 18.1 设计与实现
- 迁移：`database/migrations/20261218145303353_create_oauth_pay_channels.sql` 新增 `sys_oauth_channel`、`sys_pay_channel`；模型/仓储对应 `internal/models/{oauth_channel,pay_channel}.go`、`internal/repositories/{oauth_channel,pay_channel}.go`。
- 三方登录：`internal/services/oauth/service.go`；handler/DTO `internal/handlers/admin/oauth_handler.go`、`internal/requests/admin/oauth_request.go`。
  - 平台：`wechat` / `alipay`，driver 全局唯一且创建后不可变更（重复/变更 422）。
  - 密钥：`app_secret`、`private_key` 通过 `app.Cipher().Encrypt` 密文落库，列表统一脱敏为 `********`；更新留空保持原值；切换平台字段按驱动清理。
  - `extra_json`：空串更新表示保持原值；非空按对象合并——敏感键（如 `alipay_public_key`）留空或传脱敏占位保持原值、非空重新加密；非敏感键（`gateway`）按提交值更新/清空；非法 JSON/非字符串值 422。
  - 自检：`POST /oauth/channel/test`（复用 `oauth:channel:update` 权限）只校验字段完整性（微信 AppID+AppSecret；支付宝 AppID+应用私钥+支付宝公钥+网关 URL 格式），不发起真实授权请求。
  - 接口权限：`oauth:channel:list`、`create`、`update`、`delete`；种子新增系统管理下「三方登录」页面与 3 个按钮。
- 支付渠道：`internal/services/pay/service.go`；handler/DTO `internal/handlers/admin/pay_handler.go`、`internal/requests/admin/pay_request.go`。
  - 类型：`wechat` / `alipay` / `mock`，driver 全局唯一且不可变更；`mock` 清空全部凭据与回调地址、自检直接通过。
  - 密钥：`api_v3_key`、`merchant_private_key`、`app_private_key`、`alipay_public_key` 全部密文落库、列表脱敏；更新留空保持原值；按驱动清理另一类型专属字段。
  - 校验：微信必填 AppID/商户号/APIv3 密钥/证书序列号/商户私钥/回调地址；支付宝必填 AppID/应用私钥/支付宝公钥/回调地址，网关可空且必须是 http(s)；回调/网关 URL 校验。
  - 自检：`POST /pay/channel/test`（复用 `pay:channel:edit` 权限）校验字段完整性与 URL 格式，不发起真实支付请求。
  - 接口权限：`pay:channel:list`、`add`、`edit`、`delete`；种子新增「支付管理」根目录与「渠道管理」页面及 3 个按钮。
- 审计：`app/middleware/middleware_observability.go` 的模块/操作映射补充 `oauth`（三方登录渠道）与 `pay`（支付渠道）。
- 种子：新增支付管理根目录、渠道管理与三方登录页面、按钮，菜单/授权总数 106。

### 18.2 任务
| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T36 | S9 迁移、OAuth/Pay 模型与仓储 | `database/migrations/20261218145303353_create_oauth_pay_channels.sql`、`internal/models/{oauth_channel,pay_channel}.go`、`internal/repositories/{oauth_channel,pay_channel}.go` | `go run . migrate` 成功；表与索引生效 | 已完成（2026-12-18） |
| T37 | 三方登录渠道服务/接口/权限/自检 | `internal/services/oauth/service.go`、`internal/handlers/admin/oauth_handler.go`、`internal/requests/admin/oauth_request.go`、`app/routes/admin.go` | 加密脱敏、driver 唯一不可变、extra_json 合并、自检与删除生效 | 已完成（2026-12-18） |
| T38 | 支付渠道服务/接口/权限/自检 | `internal/services/pay/service.go`、`internal/handlers/admin/pay_handler.go`、`internal/requests/admin/pay_request.go`、`app/routes/admin.go` | 三驱动校验、密钥脱敏/留空保持、自检、删除重建生效 | 已完成（2026-12-18） |
| T39 | S9 种子、单测、接口/浏览器验收与文档回填 | `database/seeders/admin.go`、`internal/services/{oauth,pay}/*_test.go`、`app/middleware/middleware_observability.go`、`docs/product/admin-backend-integration.md` | `go test ./...` 通过；三方登录/支付渠道页浏览器验收；测试数据清理 | 已完成（2026-12-18） |

## 19. 两步验证（2FA / 受信设备）（已实现）

### 19.1 设计与实现
- 迁移：`database/migrations/20261218152751906_create_admin_2fa.sql` 新增 `admin_user_totp`、`admin_user_totp_recovery`、`admin_user_trusted_device`；模型/仓储 `internal/models/admin_user_totp*.go`、`admin_trusted_device.go` 及对应 repositories。
- TOTP：`internal/services/auth/totp.go` 实现 RFC 6238(SHA1/6 位/30 秒，±1 窗口)、随机 Base32 密钥、`otpauth://` URL；密钥经 `app.Cipher().Encrypt` 密文落库。恢复码 10 个 `XXXXX-XXXXX`，仅存 SHA-256 哈希，使用一次后物理删除。
- 登录挑战：`internal/services/auth/challenge.go`；密码 + 验证码/锁定校验通过后：
  - `security.totp_enabled=true` 且已绑定：返回 `require_2fa=true`、`challenge_token`、`expires_in=300`，不签发 token；`POST /auth/2fa/login` 用 6 位动态码或恢复码完成。
  - 未绑定且 `security.require_2fa=true`：返回 `require_2fa_bind=true` 与绑定挑战；`POST /auth/2fa/bind/setup` 获取密钥/otpauth，`POST /auth/2fa/bind/activate` 激活并签发会话、一次性返回恢复码。
  - 错误码：`10012` 挑战过期/已作废，`10013` 两步验证码错误；挑战 5 分钟一次性缓存。
- 个人中心：`GET /auth/2fa/status`、`POST /auth/2fa/setup|activate|disable|recovery-codes`；均需当前密码确认，关闭与重生成需动态码/恢复码；关闭后删除绑定并吊销全部会话；`profile:2fa` 加入非超管个人权限列表。
- 受信设备：`internal/services/auth/trusted_device.go`；登录/2FA 成功且 `remember_device=true` 时写 HttpOnly cookie `axon_admin_device`(30 天)，设备表仅存令牌 SHA-256 哈希；`GET /auth/trusted-devices` 返回 label/last_ip/last_seen_at/expires_at/current；`POST /auth/trusted-devices/revoke` 支持单条或全部移除并清除当前 cookie；修改密码、停用或删除账号自动清理受信设备。
- 管理员重置：`POST /user/reset-2fa?id=` 删除目标用户 TOTP 与恢复码并吊销全部会话；用户删除同步清理 2FA/受信数据。
- 安全设置：`security.require_2fa`(默认 false)加入 `sysconfig.SecuritySettings` 与 `/site/security` 请求；`security.totp_enabled` 为总开关。
- 审计：`app/middleware/middleware_observability.go` 对 `/admin/api/auth/*` 请求体的 `code`/`captcha_code` 脱敏为 `***`。

### 19.2 任务
| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T40 | 2FA 迁移、TOTP/恢复码模型与算法 | `database/migrations/20261218152751906_create_admin_2fa.sql`、`internal/models/admin_user_totp*.go`、`internal/services/auth/totp.go` | 迁移成功；TOTP/恢复码单测通过；密钥密文存储 | 已完成（2026-12-18） |
| T41 | 登录挑战、登录内绑定、个人中心 2FA 与受信设备 | `internal/services/auth/{service,login,challenge,profile_2fa,totp,trusted_device}.go`、`internal/handlers/admin/auth_handler.go`、`internal/requests/admin/auth_request.go`、`app/routes/admin.go` | 绑定/激活/登录/恢复码/关闭/重生成；受信设备列表/撤销；重置 2FA；强制绑定开关 | 已完成（2026-12-18） |
| T42 | 2FA 联调验证、审计脱敏与文档回填 | `app/middleware/middleware_observability.go`、`internal/services/{auth,rbac}/*_test.go`、`docs/product/admin-backend-integration.md` | 接口链路与浏览器 2FA 登录/个人中心验收；测试数据清理 | 已完成（2026-12-18） |

## 20. 工程维护（2026-12-18）

### 20.1 设计与实现
- **迁移目录**：升级 Axon v0.2.8 后迁移统一放在 `database/migrations/`。根 `migrations/` 下 9 个 SQL 已迁移并删除旧目录；`README.md`、`AGENTS.md`、架构/需求文档与模型注释已同步；`go run . migrate:status` 与 `axon make migration` 均走新目录。
- **`.gitignore`**：补全常见忽略项——运行时数据(`/storage/`、`*.db`、`*.sqlite*`)、本地环境(`.env`、`.env.*`，保留 `.env.example`)、Go 产物(`/bin/`、`*.test`、`*.out`、coverage)、前端依赖与构建产物(`node_modules/`、`resources/apps/manager/dist/`、`/public/manager/`)、日志/临时文件、IDE/OS 文件。
- **`platform-config.json` 移除**：默认平台配置内联到 `resources/apps/manager/src/config/index.ts` 的 `DEFAULT_PLATFORM_CONFIG`，`getPlatformConfig` 不再请求静态 JSON；动态站点品牌仍由 `GET /admin/api/brand` 覆盖，账号布局/外观偏好仍存 localStorage 响应式存储；`ApiBaseUrl` 保留 `setConfig`/`VITE_API_URL`/同源 `/admin/api` 回退。已删除 `resources/apps/manager/public/platform-config.json` 并重建 `public/manager/`。
- **超级管理员保护**：新增 `models.AdminBuiltinUsername`；`internal/services/user/super_admin.go` 与 `service.go` 保护：
  - 内置 `admin` 账号禁止改名、停用、设置有效期、删除、移除超级管理员角色；
  - 任意超级管理员角色用户更新为停用/移除超管角色/设置有效期前检查是否仍有其它启用超管，至少保留一个启用超级管理员；
  - 删除超级管理员用户时若不存在其它启用超管则拒绝；
  - 角色服务原有内置超管角色禁止改标识/停用/删除的保护保持；前端隐藏/禁用内置 admin 用户与超管角色的删除入口。
- **service 文件组织约定**：参数/返回/分页/Query 结构体留在同一 service 包，规模变大时拆到 `types.go`（不跨包搬移；只有跨服务共享类型才提升到 `internal/shared` 或独立 contract 包）；方法按子领域拆文件（已有 `attachment/{service,upload,image}.go`、`auth/{service,login,profile,profile_2fa,challenge,totp,trusted_device}.go`、`user/{service,query,super_admin}.go`、`monitor/{service,system}.go` 等）；规范已写入 `docs/architecture/project-structure.md`。

### 20.2 任务
| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T43 | 迁移目录迁移到 `database/migrations` | `database/migrations/*.sql`、`README.md`、`AGENTS.md`、文档路径 | `migrate:status` 全部 ran；`axon make migration` 输出新目录；旧目录删除 | 已完成（2026-12-18） |
| T44 | `.gitignore` 补全 | `.gitignore` | 临时 git 仓验证构建产物/依赖/密钥/运行时忽略，源码与迁移保留 | 已完成（2026-12-18） |
| T45 | 移除 `platform-config.json` 并内联默认配置 | `resources/apps/manager/src/config/index.ts`、`brand.ts`、`utils/utils.ts`、`useLayout.ts`、`docs/architecture/admin-frontend-api-analysis.md` | typecheck/build 通过；无 `platform-config.json`；管理后台正常挂载 | 已完成（2026-12-18） |
| T46 | 超级管理员保护、service 结构规范与回归 | `internal/services/user/{service,super_admin}.go`、`internal/models/admin_constants.go`、`database/seeders/admin.go`、前端用户/角色删除入口、`docs/architecture/project-structure.md` | 内置/最后一个超管不可删除或绕过；API 422 验证；`go build ./...`、`go test ./...` 通过 | 已完成（2026-12-18） |

## 21. Service 拆分 / 框架分页 / 类型化响应（已实现）

### 21.1 设计与实现
- **service 同业务域拆文件**：所有参数/返回/Query/分页结构体留在所属 `internal/services/<domain>/` 包的 `types.go`，方法按职责拆子文件，不跨包也不新增重复约定；主要拆分：`email/{service,types,channel,template,send,log}.go`、`sms/{service,types,channel,template,send,log}.go`、`cron/{service,types,task,validate,execute,log}.go`、`dict/{service,types,type,item,import}.go`、`role/{service,manage,types}.go`、`menu/{service,manage,types}.go`、`attachment/{service,types,file,policy,upload,chunk,image}.go`、`storage/{service,types,channel,driver,validate}.go`、`notify/{service,types,alert}.go`、`user/{service,types,query,user,extra,super_admin}.go`、`auth/{service,types,login,profile,profile_2fa,challenge,totp,trusted_device}.go`、`monitor/{service,types,info,redis,mysql,logs,system,runtime_info}.go`、`oauth/{service,types,channel,extra}.go`、`pay/{service,types,channel,helpers}.go`。当前单文件最大 350 行。
- **框架分页接入**：业务查询结构体嵌入或直接使用 `github.com/yekern/axon/database.Query`；服务结果统一返回 `*database.ListResult[T]`，删除各域自定义 `PageResult/TaskPage/LogPage/TemplatePage/TypePage/ItemPage`；handler 统一调用 `c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))`，由 Axon 输出 `{code,message,data:[...],pagination:{total,page,page_size},request_id}`；`internal/shared/pagination.Normalize` 仅复用框架 `DefaultPageSize/MaxPageSize` 常量做兜底归一。
- **前端分页兼容**：`resources/apps/manager/src/utils/http/index.ts` 的 `normalizeEnvelope` 识别顶层 `pagination` 并把 `data` 数组归一化为页面既有 `data = {items,total,page,page_size}`，旧页面代码无需逐页改动。
- **类型化响应**：新增 `internal/shared/response.IDResult` 供各域 Create/Update 统一返回 `{id}`；移除全部 handler/service 的响应 `map[string]any`，改为各域 `types.go` 中的结构体（`auth.CaptchaResult/TwoFAStatusResult/TwoFASetupResult/RecoveryCodesResult`、`notify.InboxResult/CountResult`、`cron.RunResult`、`email.PreviewResult/TestSendResult`、`sms.TestSendResult`、`attachment.ChunkResult/DeleteResult/RestoreResult/PurgeResult/AbortResult` 等）；仅保留 GORM `Updates(map[string]any{...})` 与 JSON 解析等内部用法。

### 21.2 任务
| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T47 | 各业务域 service 文件拆分与 types.go 归位 | 各 `internal/services/<domain>/` | 单文件 ≤350 行；编译与单测通过；不跨包搬移结构体 | 已完成（2026-12-18） |
| T48 | 框架分页器与标准分页信封接入 | 各 service Query/List、`internal/handlers/admin/*`、`internal/shared/pagination/pagination.go`、`resources/apps/manager/src/utils/http/index.ts` | `database.Query` + `database.ListResult[T]` + `c.Paginate`;前端页面分页列表正常显示 | 已完成（2026-12-18） |
| T49 | 响应结构体化与回归验收 | `internal/shared/response/response.go`、各域 `types.go`、`internal/handlers/admin/*` | 无 `map[string]any` 响应输出；接口/浏览器/单测/构建通过 | 已完成（2026-12-18） |

## 22. 业务闭环 / 安全审查 / 前端 E2E（已实现）

### 22.1 审查范围与修复
- 采用三条并行只读审查线：后端业务闭环与完整性、安全审查、前端-后端 API 与交互契约；结合本地 `routes:list`、单元测试、curl 接口验证与浏览器实测，修复确认的高价值问题。
- **权限与数据一致性**：RBAC 权限查询与动态菜单查询加入 `admin_role` 启用/未删除约束；用户新增/编辑禁止非超管授予超级管理员角色或操作超管账号；临时权限仅允许授予自身拥有的权限且禁止非超管自授；软删除用户/角色/岗位/字典唯一键重建改用 `Unscoped` 查重；禁用渠道禁止创建为默认渠道；菜单删除同步清理 `admin_user_extra_permission`；工作台 `jobs` 统计接入 cron 任务仓库；存储上限与分片阈值比例校验。
- **安全加固**：审计快照扩展敏感键（pay/storage/oauth 密钥、`config_value` 随敏感 `config_key` 脱敏、嵌套 JSON/查询串递归脱敏）；登录日志列表强制按权限限定登录路径并纳入 2FA 登录；`clientconfig` 改写 `security./storage./brand./notify.` 键需对应领域权限；`site/security` 与 `site/storage` GET 需 `site:settings:list`，imgproxy key/salt 与 sysconfig 存储加密且响应固定脱敏、留空/掩码保存保留原值；附件列表/模块需 `attachment:list`、私有附件访问按权限/上传者限制、秒传复用人归属、分片会话绑定用户、补齐 `.xht/.mhtml/.xml` 等危险后缀与文件响应 CSP/nosniff/附件化、图片变体像素上限；cron HTTP 与通知 Webhook 改用框架 `SafeURL` 出站客户端（`[http_client] allow_private_ips=false` 默认拒绝内网/回环/元数据地址，可按需显式开启）；2FA 挑战最多 5 次错误后作废、登录锁定/验证码计数键用户名大小写归一；xlsx 读取限制归档条目数与解压大小。
- **前端交互与契约**：角色权限抽屉等待菜单树与角色权限加载完成才允许提交、加载失败报错、空权限集合可保存、提交异常不再永久 loading；ReDialog 仅在提交成功时关闭，失败保持弹窗与已填数据并恢复按钮 loading（覆盖成员/部门/角色/岗位/字典/菜单弹窗）；会话过期后登录/验证码/2FA 绑定/品牌等公开接口不被拦截；`initRouter` 与登录链路网络异常有明确错误提示；站点安全设置补充强制绑定 2FA 开关与加载前禁止保存；用户新增密码输入隐藏、个人中心密码长度上限对齐 128；监控日志按 `monitor:log:view` 才加载尾部；客户端配置候选加载按权限跳过；API TypeScript 类型与分页/ID/响应契约对齐；此前已修复菜单中文/语言切换与头像 404。

### 22.2 前端 E2E
- 工具：`@playwright/test@1.56.1`（复用本地 Chromium 缓存，无需额外下载浏览器），配置 `resources/apps/manager/playwright.config.ts`，脚本 `pnpm -F manager e2e`。
- 用例：`e2e/auth.spec.ts`（错误凭证不跳转 + admin 登录；中英文侧边栏与菜单列表切换）、`e2e/user-form.spec.ts`（弱密码提交失败后弹窗仍打开且用户名/昵称/密码保留）、`e2e/monitor.spec.ts`（进程/主机 CPU 显示真实百分比；系统日志页列出 `app.log` 并展示日志尾）。
- 运行前提：后端已启动并托管最新 `public/manager`（默认 `E2E_BASE_URL=http://127.0.0.1:28080`）；执行 `pnpm -F manager build && pnpm -F manager e2e`。

### 22.3 任务
| 编号 | 行为切片 | 主要文件 | 验收线 | 状态 |
|---|---|---|---|---|
| T50 | RBAC/超管/临时权限/唯一键/默认渠道/工作台统计修复 | `internal/services/{rbac,menu,user,role,post,dict,storage,email,sms,shell}/` | 越权与一致性接口/单测通过 | 已完成（2026-12-18） |
| T51 | 审计脱敏、配置域权限、站点密钥、附件与出站安全加固 | `app/middleware/middleware_observability.go`、`app/routes/admin.go`、`internal/services/{audit,clientconfig,site,sysconfig,attachment,cron,notify,auth}/` | 接口实测脱敏/权限/加密/CSP/SafeURL/限制生效 | 已完成（2026-12-18） |
| T52 | 前端权限抽屉、弹窗闭环、会话白名单、2FA 设置与契约修复 | `resources/apps/manager/src/` | typecheck/build 通过；浏览器验证 | 已完成（2026-12-18） |
| T53 | Playwright E2E 与最终回归 | `resources/apps/manager/{playwright.config.ts,e2e/}`、`docs/` | `pnpm -F manager e2e` 全部通过；Go 构建/测试通过 | 已完成（2026-12-18） |

### 22.4 已知保留边界
- 登录风控评分配置与受信设备风控联动仍仅保存配置/设备数据，尚未接入登录评分引擎；`image_processor=imgproxy` 仅保留配置，当前仍只生成本机缩略图；云存储直传端点保持兼容桩（`direct_upload=false`）；监控运行信息的 `alloc_rate_mb_s / gc_cpu_percent / sched_latency_p99_ms`、应用 commit/演示模式、公网 IP 归属地仍为占位值；`data_scope` 仅存储回显未按域过滤；前端 `must_change_password` 分支为预留契约。以上均在后续迭代中按模块补齐。
