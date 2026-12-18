# 管理后台前端架构与接口分析

> 状态：草稿｜日期：2026-12-18
> 关联代码：`resources/apps/manager/`、`resources/packages/shared/`
> 契约：无（本文为后端对接的事实基线，接口契约以代码为准）
> 取代：无｜被取代：无

本文基于对 `resources/apps/manager` 源码的静态扫描与阅读整理（2026-12-18），描述前端架构、请求/响应契约、认证流程、动态菜单与全部 API 调用点，作为后端（Axon）逐片对接的依据。

## 1. 总览

| 项 | 现状 |
|---|---|
| 技术栈 | Vue 3 + TypeScript + Vite 7 + Element Plus 2.14.7（带 `patches/element-plus@2.14.7.patch`）+ Pinia + vue-router 4 + vue-i18n（zh/en/ko）+ ECharts + TipTap + Tailwind 4 + `@pureadmin/*` |
| 工程 | pnpm workspace：`resources/apps/manager`（应用）+ `resources/packages/shared`（`@axon/shared`，目前为空壳） |
| 前端构建 | `pnpm build:manager`（根脚本），产物由 `vite.config.ts` 输出到 `../../../internal/web/manager`（旧项目 Go embed 约定）；`base: /manager/` |
| 开发服务器 | `pnpm dev`，端口默认 8848；`/admin` 代理默认指向 `http://localhost:18080`（`VITE_PROXY_TARGET` 可覆盖）；当前后端 `config.toml` 端口为 `28080`，需对齐 |
| 路由模式 | `VITE_ROUTER_HISTORY=hash`（hash 路由，无 SPA fallback 需求）；静态路由 + 登录后 `GET auth/menus` 动态路由 |
| 平台配置 | 默认配置内联在 `resources/apps/manager/src/config/index.ts`（已移除 `public/platform-config.json`）；启动时 `getPlatformConfig` 直接注入默认值，动态品牌由 `GET /admin/api/brand` 覆盖；`ApiBaseUrl` 为空时回退 `VITE_API_URL`，再回退同源 `/admin/api` |
| 本地存储 | Cookie：`authorized-token`（JSON `{accessToken, expires, refreshToken}`）、`multiple-tabs`；localStorage：`user-info`（avatar/username/nickname/roles/permissions/refreshToken/expires）、`axon-locale` |
| 备注 | 前端注释引用了旧项目的 `docs/architecture/login-captcha-design.md`、`admin-totp-2fa-design.md`、`login-risk-control-design.md`、`login-notice-design.md`、`docs/specs/configuration.md`、`docs/design/login-visual-design.md`，这些文档未随工程迁入；本文的流程契约是从源码反推的 |

## 2. 请求层与响应契约

### 2.1 Base URL 与封装

- 拼接逻辑：`src/utils/utils.ts` 的 `BaseURLApi(path)`：
  1. `getConfig("ApiBaseUrl")`（运行时 `setConfig` 可覆盖）
  2. `import.meta.env.VITE_API_URL`
  3. 同源 `/admin/api`
  路径首尾斜杠归一，最终为单斜杠。
- 调用封装：`src/utils/request.ts`：`get(path, params)`（query）、`post/put(path, data)`（JSON body）、`del(path, params)`（query）、`upload(path, FormData, config)`（multipart）；`src/utils/download.ts` 使用 `responseType: "blob"` 下载导出文件。
- axios 实例：`src/utils/http/index.ts`；默认超时 10s；`qs.stringify` 作为 `paramsSerializer`（注意数组/嵌套参数的 query 形式）；默认头 `Accept: application/json, text/plain, */*`、`Content-Type: application/json`、`X-Requested-With: XMLHttpRequest`。

### 2.2 拦截器行为（必须兼容）

- 请求拦截器：
  - 白名单按 URL 后缀：`/refresh`、`/login` 不注入 token。
  - 其余请求读取本地 token 信息：若 access 过期且存在 refreshToken，则调用 `POST auth/refresh`（body `{refreshToken}`）刷新；并发请求排队等待刷新结果并注入新 `Authorization: Bearer <accessToken>`；刷新失败则拒绝队列并触发强制登出（整页刷新回 `#/login`）。
  - 无 token 时直接放行（由后端判定）。
- 响应拦截器（旧契约）：
  - **业务成败都 HTTP 200**，前端通过响应体判断成败；响应体 `{success: false, code: 10002}` 且 URL 不以 `/login` 结尾时，触发统一登出（清 cookie/localStorage/store/路由，回 `#/login`；`/refresh` 场景强制 reload）。
  - 非 2xx / 网络错误走 axios reject 分支，附带 `X-Request-Id` 响应头到错误信息。
  - `beforeResponseCallback` 可用于导出下载读取 `content-disposition`。
- 结果判定与文案（`src/utils/result.ts`）：
  - `isOk(res)`：`res.success === true || res.code === 0`（已同时兼容旧 `success` 与新 `code===0` 两种成功形态）。
  - `errText(res, fallback)`：非 zh 或后端无 message 时先查词表 `err.<code>` → 再取 `message` → 再取字符串型 `data` → `fallback`；若 `res.request_id` 存在则追加 `[request_id: ...]`。
  - `errorMessage(error, fallback)`：取 axios error.message。
  - 直接读取 `res.success` 的位置仍有约 20+ 处（`store/modules/user.ts`、`config/brand.ts`、`api/upload.ts`、`api/site.ts`、`api/clientconfig.ts`、`ReAssetPicker`/`ReAvatar`/`ReUpload` 等），若后端信封不含 `success`，需要在前端拦截器统一归一化或在各调用点改为 `isOk`。

### 2.3 响应信封

```ts
// src/types/api.ts
interface ApiEnvelope<T = unknown> {
  success?: boolean;   // 旧约定；isOk 亦接受 code===0
  code?: number;       // 0=成功；非 0 业务错误码
  message?: string;
  data?: T;
  request_id?: string; // 与响应头 X-Request-Id 同值
}
```

- 旧契约：成功可仅 `success: true`（无 `code`）；失败 `success: false` + `code` + `message`，且兼容旧约定把 `message` 也放到 `data`（前端 `errText` 在无 message 时会读字符串型 `data`）。
- 新契约（前端已部分兼容）：`code === 0` 视为成功。
- 分页信封：多数分页接口 `data` 形如 `{items, total, page, page_size}`（具体字段以各页读取为准）；`attachment/page`、`user/list` 等以对应 API 文件类型为准。

### 2.4 错误码面

前端词表 `src/locales/{zh,en,ko}/error.ts` 定义 `err.<code>` 文案；业务逻辑中硬编码依赖的码：

| 码 | 前端语义 / 处理 |
|---|---|
| 10002 | 未登录/凭证失效：除 `/login` 外响应拦截器统一登出；登录页 10002/10003 计入失败次数 |
| 10003 | 无权限；登录页同样计入失败次数 |
| 10009 | 需要图形验证码（登录流程进入挑战态并拉图） |
| 10010 | 图形验证码错误/过期（换图重试） |
| 10011 | 登录失败过多被锁定（15 分钟；收起验证码区） |
| 10012 | 2FA 挑战过期/已作废（回密码步） |
| 10013 | 2FA 动态码错误（原地重试） |
| 10008 | 导出超出上限 |
| 10014 | demo 只读环境拦截（旧项目语义） |
| 10015 | 限流（文案：请求过多稍后再试） |
| 10016 | 账号过期/停用（文案） |
| 20401–20408 | 上传：大小/类型/频率/配额/分片会话/内容校验等（`api/upload.ts` 对 20401/20402/20404/20407 不重试，merge 对 20405/20406 重试一次） |
| 20001–20008 | 短信域（无渠道/禁用/模板/发送失败/频控/超限/验证码过期/验证码错误） |
| 20101–20104 | 定时任务域（表达式/内置动作/执行失败/executor 不支持） |
| 20301–20303 | 字典域（类型键冲突/类型仍有条目/条目值冲突） |
| 20501–20505 | 邮件域（无渠道/禁用/模板/发送失败/模板参数缺失） |
| 10006 / 10007 | 前端词表：10006=系统错误、10007=请求超时（注意与 Axon 预定义 ErrConflict=10006、ErrPayloadTooLarge=10007 语义不同） |

## 3. 认证与会话

### 3.1 登录

- `POST admin/api/auth/login`，body：
  ```json
  { "username": "", "password": "", "captcha_id": "", "captcha_code": "", "remember_device": false }
  ```
  `captcha_id`/`captcha_code` 仅在挑战态非空；`remember_device` 为“记住此设备”。
- 响应 `data`（`src/api/user.ts` `UserResult`）：
  - 成功：`accessToken`、`refreshToken`、`expires`（RFC3339 字符串可被 `new Date()` 解析）、`avatar`、`username`、`nickname`、`roles: string[]`、`permissions: string[]`；可选 `last_login: {at, ip, province, city}`、`must_change_password`。
  - 2FA 中间态：`require_2fa: true` + `challenge_token`（一次 5 分钟）；强制绑定态：`require_2fa_bind: true` + `challenge_token`；`recovery_codes?: string[]`、`expires_in?`。
- 前端 `setToken(data)` 只在 `data.success` 为真且存在 `accessToken` 时写入会话；`roles` 用于菜单 `meta.roles` 过滤；`permissions` 用于按钮权限（`v-auth` / `hasAuth` / `hasPerms`），超管通配符为 `*:*:*`（`matchPerms` 对 `["*:*:*"]` 直接放行）。
- 渐进式图形验证码（`useLoginFlow.ts`）：
  - 前端本地镜像阈值 `CAPTCHA_AFTER_FAILURES = 3`：登录失败码 10002/10003 累计，满 3 次展示验证码并 `GET auth/captcha`。
  - `GET auth/captcha` 响应 data：`{captcha_id, captcha_image (data:image/png;base64,...), captcha_enabled}`；`captcha_enabled=false` 时退出挑战态。
  - 登录返回 10009（需验证码）或 10010（码错/过期）进入/保持挑战态；10011（锁定）退出挑战态并清零失败计数。
  - 2FA 步骤：`POST auth/2fa/login`（`{challenge_token, code, remember_device}`）；绑定步骤：`POST auth/2fa/bind/setup` / `auth/2fa/bind/activate`；个人中心：`GET auth/2fa/status`、`POST auth/2fa/setup|activate|disable|recovery-codes`。

### 3.2 token 刷新与登出

- `POST admin/api/auth/refresh`，body `{refreshToken}`；响应 data `{accessToken, refreshToken, expires}`（轮换后的新对）。刷新失败返回 `success: false, code: 10002`（前端强制登出/reload）。
- `POST admin/api/auth/logout`：无 body；前端先调用（失败不阻断）再本地清会话。若已失效可能返回 10002 触发拦截器登出，行为一致。
- `GET admin/api/auth/userinfo`：`refreshUserInfo` 读取 `avatar/nickname/username/roles`（返回结构建议同登录用户字段，不含 token）。
- `POST admin/api/auth/verify-password`：body `{password}`，锁屏解锁校验，不签发新会话。
- `GET admin/api/auth/profile` + `POST admin/api/auth/profile`：个人资料读/写（`id, username, nickname, avatar, email, mobile, roles, login_at, login_ip`）；写请求体 `{avatar, nickname, email, mobile}`。
- `POST admin/api/auth/change-password`：body `{password, new_password, new_password_confirm}`；成功后前端延时本地登出。
- 受信设备：`GET auth/trusted-devices` → `TrustedDeviceItem[]`；`POST auth/trusted-devices/revoke`（`{id?}` 或 `{all:true}`）。

### 3.3 登录后首屏时序

1. `main.ts` 调用 `getPlatformConfig` 注入内置默认配置 → 挂载应用；同时 `loadBrand()` 请求 `GET admin/api/brand`（无 token，失败静默回退内置默认品牌）。
2. 未登录路由守卫跳 `/login`；登录成功后 `setToken` 写入会话。
3. `initRouter()` 请求 `GET admin/api/auth/menus` → `handleAsyncRoutes` 注册动态路由 + `handleWholeMenus` 生成侧边栏；成功后跳 `getTopMenu(true).path`（默认静态 `Home` → `/welcome`）。
4. 布局挂载：`NotifyBell` 拉 `GET notify/list` 并每 30s 轮询 `GET notify/unread`；`welcome` 页面拉 `GET dashboard/overview`。
5. 其他壳内触发：侧边栏/页签等纯前端状态；锁屏 `verify-password`；个人中心 `profile`/`2fa/status`/`trusted-devices`。

## 4. 动态菜单与权限

- `GET admin/api/auth/menus` 返回路由树数组（`ApiEnvelopeFull<Array<any>>`）。前端 `addAsyncRoutes` 要求：
  - 每项字段：`path`、`name`、`component?`、`meta{title, icon?, rank?, showLink?, roles?, keepAlive?, frameSrc?, extraIcon?}`、`children?`、`redirect?`。
  - 目录节点（有 `children`）不需要 `component`；`redirect` 缺省取第一个子节点 `path`；`name` 缺省取首子 `name + "Parent"`。
  - 叶子节点 `component` 通过**子串匹配** `import.meta.glob("/src/views/**/*.{vue,tsx}")` 的 key 解析（如 `permission/menu/index` 命中 `/src/views/permission/menu/index.vue`）；不传 `component` 时用 `path` 子串匹配。
  - 子路径按绝对路径使用（如父 `/system`、子 `/system/menu`）；`meta.rank` 用于排序（顶层目录 rank=0 会被自动重排，建议 ≥1）。
  - 前端还会按 `meta.roles` 与用户 `roles` 求交集过滤（`filterNoPermissionTree`）；服务端应直接只下发当前用户有权限的目录/菜单。
- 菜单管理页（`views/permission/menu`）接口与数据：
  - `GET menu/list[?id=]`：返回树数组；列字段：`id, pid, name, title, title_i18n, type, icon, path, component, sort, is_visible, status, children?`；`type`：0=目录、1=菜单、2=按钮；`title_i18n` 为 `{en, ko, zh}` 映射，前端 `i18nText` 按当前语言取值；`is_visible`/`status` 取值 `Y/N`。
  - `GET menu/detail?id=`、`POST menu/create`、`POST menu/update`（body 同上，`pid` 根为 `"0"` 或数字；`translations` 会转为 `title_i18n` 提交）、`POST menu/delete?id=`。
- 路由/按钮权限码：按钮通过 `v-auth="'xxx'"` 或 `hasAuth()` 判断，需登录返回的 `permissions` 包含对应码；超管 `*:*:*`。前端使用的权限码示例（从 `v-auth` 扫描，全部码后续由菜单种子/权限表维护）：
  - 菜单：`permission:menu:add`、`permission:menu:edit`、`permission:menu:del`
  - 个人中心：`profile:update`、`profile:password`、`profile:2fa`
  - 其他域：`permission:user:*`、`permission:role:*`、`permission:dept:*`、`permission:post:*`、`permission:btn:*`、`dict:*`、`clientconfig:*`、`site:*`、`brand:save`、`attachment:*`、`storage:channel:*`、`notify:*`、`cron:task:*`、`audit:*:export`、`email:*`、`sms:*`、`pay:channel:*`、`oauth:channel:*`、`monitor:cache:delete`、`monitor:log:view` 等。

## 5. 接口清单（按域，共 150 个调用点）

> 所有路径均拼接在 `/admin/api` 前缀下；`${...}` 为前端模板参数。基于静态扫描汇总（含 multipart 上传、下载 URL 与 `BaseURLApi` 直链）。

### 5.1 认证、个人中心与用户（user.ts 28 + routes.ts 1）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `auth/login` | 密码登录（含验证码/2FA 中间态） |
| GET | `auth/captcha` | 获取图形验证码 |
| POST | `auth/refresh` | refreshToken 轮换 |
| POST | `auth/logout` | 登出（吊销会话） |
| GET | `auth/userinfo` | 当前用户身份/角色/权限 |
| GET | `auth/menus` | 动态路由菜单（`api/routes.ts`） |
| POST | `auth/verify-password` | 锁屏解锁校验密码 |
| GET | `auth/profile` | 个人资料读取 |
| POST | `auth/profile` | 个人资料保存 |
| POST | `auth/change-password` | 修改密码 |
| POST | `auth/2fa/login` | 2FA 第二步登录 |
| GET | `auth/2fa/status` | 2FA 状态 |
| POST | `auth/2fa/setup` | 个人中心开启 2FA 第一步 |
| POST | `auth/2fa/activate` | 个人中心激活 2FA |
| POST | `auth/2fa/disable` | 关闭 2FA |
| POST | `auth/2fa/recovery-codes` | 重生成恢复码 |
| POST | `auth/2fa/bind/setup` | 登录内强制绑定第一步 |
| POST | `auth/2fa/bind/activate` | 登录内强制绑定第二步 |
| GET | `auth/trusted-devices` | 受信设备列表 |
| POST | `auth/trusted-devices/revoke` | 移除受信设备（单台/全部） |
| GET | `user/list` | 用户分页/列表（page,page_size,keyword,dept_id,include_children） |
| POST | `user/create` | 新增用户 |
| POST | `user/update` | 编辑用户 |
| POST | `user/delete?id=` | 删除用户 |
| POST | `user/kick?id=` | 强制下线 |
| POST | `user/reset-2fa?id=` | 管理员重置用户 2FA |
| GET | `user/extra-permissions?id=` | 用户临时权限视图 |
| POST | `user/extra-permissions/grant` | 追加/续期临时权限 |
| POST | `user/extra-permissions/revoke` | 收回临时权限 |

### 5.2 权限与组织（menu 5 + role 8 + dept 4 + post 4）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `menu/list[?id=]` | 菜单树列表 |
| GET | `menu/detail?id=` | 菜单详情 |
| POST | `menu/create` | 新增菜单/按钮 |
| POST | `menu/update` | 更新菜单/按钮 |
| POST | `menu/delete?id=` | 删除菜单 |
| GET | `role/list` | 角色列表（page,pageSize） |
| GET | `role/all` | 全部角色选项 |
| POST | `role/create` / `role/update` | 新增/更新角色 |
| POST | `role/delete?id=` | 删除角色 |
| POST | `role/assign-permissions` | 角色分配菜单权限 |
| GET | `role/getMenusID?role_id=` | 角色已勾选菜单 ID |
| GET | `role/getDeptIDs?role_id=` | 角色 custom 数据范围部门 |
| GET | `org/dept/tree` | 部门树（含停用） |
| POST | `org/dept/create` / `org/dept/update` / `org/dept/delete` | 部门增改删（delete body `{id}`） |
| GET | `org/post/list` | 岗位分页（page,page_size,keyword） |
| POST | `org/post/create` / `org/post/update` / `org/post/delete` | 岗位增改删（delete body `{id}`） |

### 5.3 系统配置（dict 11 + clientconfig 5 + site 4 + brand 2）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `dict/type/list` / `dict/type/all` | 字典类型列表/全量选项 |
| POST | `dict/type/create` / `update` / `delete` | 字典类型维护（delete body `{id}`） |
| GET | `dict/item/list` | 字典条目列表 |
| POST | `dict/item/create` / `update` / `delete` | 字典条目维护 |
| GET | `dict/item/template` | 条目导入模板下载（直链 URL） |
| POST | `dict/item/import` | 条目批量导入（multipart：file + dict_type；直链 URL） |
| GET | `clientconfig/list` / `clientconfig/candidates` | 已下发配置列表 / 未下发候选 |
| POST | `clientconfig/publish` / `save` / `delete` | 下发/保存/移除下发 |
| GET | `site/security` / `site/storage` | 登录安全设置 / 存储上传策略 |
| POST | `site/security` / `site/storage` | 保存安全/存储设置 |
| GET | `brand` | 公开品牌配置（无 token，启动/登录页调用） |
| POST | `brand` | 保存站点品牌设置 |

### 5.4 附件与存储（attachment 5 + upload 9 + storage 6）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `attachment/upload-config` | 上传策略（max_size/chunk_size/max_chunks/allowed_types/direct_upload） |
| POST | `attachment/upload` | 单文件上传（multipart；query `module`） |
| POST | `attachment/chunk` | 分片上传（multipart；query `upload_id,index,total`） |
| POST | `attachment/chunk/merge` | 合并分片（`{upload_id,total,filename,module?}`） |
| POST | `attachment/chunk/abort` | 中断分片会话（`{upload_id}`） |
| POST | `attachment/direct/init` | 直传/秒传初始化（`{filename,size,hash?,module?}` → reuse/direct/proxy） |
| POST | `attachment/direct/complete` | 直传完成（`{ticket}`） |
| POST | `attachment/direct/abort` | 直传中止（`{ticket}`） |
| GET | `attachment/url?id=` | 文件信息/URL（含 width/height/thumb_url/preview_url/visibility） |
| GET | `attachment/page` | 附件分页（keyword,module,storage,source,media_type,trashed,start_at,end_at） |
| GET | `attachment/modules` | 业务模块选项 |
| POST | `attachment/delete` / `restore` / `purge` | 批量删除/恢复/彻底清除（`{ids:[]}`） |
| GET | `storage/channel/list` | 存储渠道列表 |
| POST | `storage/channel/create` / `update` / `delete` / `set-default` / `test` | 渠道维护、设默认、连通性测试 |

### 5.5 通知、定时任务与审计（notify 7 + cron 8 + audit 2）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `notify/list` | 当前用户通知（page,page_size；返回 items,total,unread） |
| GET | `notify/unread` | 未读数（轮询；`data.count`） |
| POST | `notify/read` | 标记已读（`{id}` 或 `{all:true}`） |
| GET | `notify/page` | 管理端通知历史分页 |
| POST | `notify/create` | 发布全员通知（支持 `Idempotency-Key` 头） |
| GET | `notify/alert` / POST `notify/alert` | 外发告警设置读取/保存 |
| GET | `cron/task/page` | 任务分页（name,executor,status） |
| GET | `cron/task/actions` | 内置动作列表 |
| POST | `cron/task/create` / `update` / `delete?id=` | 任务维护 |
| POST | `cron/task/toggle` | 启停（`{id,status}`） |
| POST | `cron/task/run` | 手动执行一次（`{id}`） |
| GET | `cron/log/page` | 执行日志分页 |
| GET | `audit/log/page` | 操作日志分页（module,username,action,success,path,start_at,end_at） |
| GET | `audit/log/modules` | 模块筛选项 |

### 5.6 邮件、短信、支付、三方登录与监控（email 12 + sms 11 + pay 5 + oauth 5 + monitor 7）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `email/channel/list` | 邮件渠道列表 |
| POST | `email/channel/create` / `update` / `delete?id=` / `set-default` | 邮件渠道维护（密码留空不修改） |
| GET | `email/template/page` | 邮件模板分页 |
| POST | `email/template/create` / `update` / `delete?id=` / `preview` / `test-send` | 模板维护、渲染预览、测试发送 |
| GET | `email/log/page` | 邮件发送日志分页 |
| GET | `sms/channel/list` | 短信渠道列表 |
| POST | `sms/channel/create` / `update` / `delete?id=` / `set-default` | 短信渠道维护 |
| GET | `sms/template/page` | 短信模板分页 |
| POST | `sms/template/create` / `update` / `delete?id=` / `test-send` | 模板维护、测试发送 |
| GET | `sms/log/page` | 短信发送日志分页 |
| GET | `pay/channel/list` | 支付渠道列表 |
| POST | `pay/channel/create` / `update` / `delete?id=` / `test` | 支付渠道维护与配置自检 |
| GET | `oauth/channel/list` | 三方登录渠道列表 |
| POST | `oauth/channel/create` / `update` / `delete?id=` / `test` | 三方登录渠道维护与自检 |
| GET | `monitor/info` | 运行信息总览（health/app/system/runtime/db/mysql/redis/traffic/ops/trend） |
| GET | `monitor/redis/keys` | Redis 键扫描（pattern,limit） |
| POST | `monitor/redis/keys/delete` | 删除缓存键（`{key}`） |
| GET | `monitor/redis/overview` | 缓存总览 |
| GET | `monitor/mysql/slow` | 当前慢查询（limit） |
| GET | `monitor/logs` | 日志文件列表 |
| GET | `monitor/logs/tail` | 读取日志尾部（name,lines） |

### 5.7 仪表盘（dashboard 1）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `dashboard/overview` | 首页工作台：users/jobs/attachments/audit 统计 + 14 日趋势 + 最近日志 |

## 6. 与 Axon 后端的结合点

### 6.1 Axon 已有能力映射

| 前端需求 | Axon 能力 | 说明 |
|---|---|---|
| `/admin/api` JSON API | `router`（Group、`.Auth()`、`.Perm()`、中间件） | 路由分组前缀可直接用 `/admin/api` |
| access/refresh JWT | `auth.GuardRegistry` / `JWTManager`（Sign/Parse/Refresh/Revoke/RevokeAll） | refresh 轮换 + family 重用检测，依赖 cache（Redis/memory） |
| 角色/按钮权限 | `auth.RBACAuthorizer` + `PermissionProvider`（角色→权限码，`*` 超管） | 默认 provider 为 nil（全部拒绝），必须在 `bootstrap.Options.Authorizer` 注入业务 provider |
| 请求校验 + 文案 | `validate.Validator` + `c.BindAndValidate` + i18n | 字段错误结构与前端“message 取文案”习惯需对齐 |
| 图形验证码 | `captcha.Captcha`（image/behavior，cache 存储，一次性消费） | `GET auth/captcha` 可直接生成 `Payload.Image` |
| 密码哈希 | `crypt.HashPassword` / `VerifyPassword`（bcrypt） | 与 app.key 无关 |
| 数据库/迁移 | gorm + `database.Repository` + goose `database/migrations/` + seeders | ID 策略默认 snowflake（大于 JS 安全整数，JSON 输出需注意） |
| 静态资源 | `serve` 用 `routerwire.StaticHandler(app.Router().Handler(), cfg.Vite.PublicDir)` | 现前端产物目录是 `internal/web/manager`，Axon 静态目录是 `public`（`[vite] public_dir`），需二选一对齐 |
| 定时任务/邮件/短信/存储/队列/通知 | `cron` / `mail` / `sms` / `filesystem`（local/s3/oss/...） / `queue` / `notification` | 后续各业务域可基于这些能力实现 |
| 请求 ID | 框架 RequestID 中间件 + 信封 `request_id` | 需确认是否同时写 `X-Request-Id` 响应头（前端错误分支读取） |

### 6.2 主要落差与集成注意事项

1. **响应契约不一致**：Axon 标准信封 `{code, message, data, request_id}` + 按 HTTP 状态码区分失败；前端当前按“业务失败恒 HTTP 200 + `success` 字段”设计（但 `isOk` 已兼容 `code===0`）。需要二选一：前端在 http 拦截器/结果工具做薄适配（归一化 `success`、把带信封的 HTTP 4xx/5xx 转为业务结果处理），或后端做旧契约兼容层。→ 见需求文档 Q-01。
2. **错误码语义差异**：前端硬编码 10009–10013（登录/2FA）、204xx（上传）等；Axon 预定义 10006=conflict、10007=payload too large，而前端词表 10006=系统错误、10007=请求超时。后续需要项目级错误码约定并统一映射。
3. **静态托管路径**：前端构建 outDir 为 Axon 的 `public/manager`（`[vite] public_dir="./public"`）；`base=/manager/` 与 `/manager/logo.webp` 按子路径构建；默认平台配置内联到 JS，不再产出 `platform-config.json`。当前 `internal/web/manager` 是旧 embed 约定产物，需清理。
4. **开发代理端口**：`vite.config.ts` 代理默认 `localhost:18080`，当前 `config.toml` 是 `28080`，需对齐（或每次用 `VITE_PROXY_TARGET`）。
5. **CSRF/公开写接口**：Axon CSRF 对无 `Authorization: Bearer` 的 unsafe 方法 fail-closed；`POST auth/login`、`POST auth/refresh` 等公开接口必须显式 `.NoCSRF()`（或按框架 Bearer 豁免逻辑处理）。
6. **鉴权入口与 10002**：Axon `.Auth()` 默认返回 HTTP 401 + `{code:10002,...}`；若采用前端适配方案，拦截器需把 401 信封转为业务失败并触发统一登出；若不改造前端，则需自定义中间件输出旧契约。
7. **权限来源**：Axon JWT 只携带 `UserID/Roles`，权限码由 `Authorizer` 在请求时解析；这与前端“登录返回 permissions 数组 + 按钮校验”一致，但需建 `admin_user/admin_role/admin_menu/admin_user_role/admin_role_menu` 等表并把角色/菜单权限映射为权限码；修改菜单/角色后需让 RBAC 缓存失效（`InvalidateAll` 或 `InvalidateUser`）。
8. **动态菜单字段**：需要后端表 + 树构建 + `title_i18n` 本地化 + `component` 映射（如 `permission/menu/index`）；`auth/menus` 只返回有权限且启用的目录/菜单，避免前端出现死链/越权路由。
9. **ID 精度**：前端多数 DTO 将 `id` 声明为 `string`，但 `menu` 页局部用 `number`；Axon 雪花 ID 超过 JS 安全整数，建议 API 统一输出字符串 ID（或采用 auto 策略）。`pid` 根值前端使用 `"0"`/数字混用，需要后端灵活解析。
10. **查询参数序列化**：前端用 `qs.stringify`，数组/嵌套参数可能编码为 `ids[]=1&ids[]=2` 或 `ids[0]=`；后端 query 绑定要按实际请求格式验证（尤其 `ids`、`allowed_types`、筛选数组）。
11. **上传链路**：分片/直传/秒传/附件回收站/存储渠道/签名 URL 是一整个域，Axon 仅提供 `filesystem` 驱动基础；需单独切片设计。
12. **未迁入的旧设计文档**：登录验证码/2FA/风控/登录提醒等细节只能从源码推断；后续实现如与原项目行为有歧义需确认。
13. **Axon 内置能力与旧后台功能面**：用户/角色/菜单/组织/岗位/字典/客户端配置/站点设置/附件/通知/cron/审计/邮件/短信/支付/三方登录/监控共 15+ 域、150 个调用点；必须按切片推进，每片单独补契约、迁移、路由、权限码与验收。
14. **前端资源/壳行为**：`GET brand` 无 token 且启动即调用；`notify/unread` 30s 轮询；`welcome` 调用 `dashboard/overview`；这些壳依赖在未做业务域前也应先有稳定响应，避免控制台噪音或错误弹窗。

## 7. 假设与待核对

- 默认 `ApiBaseUrl` 为空，走同源 `/admin/api`；如部署到独立域名需通过 `setConfig({ ApiBaseUrl })`、`VITE_API_URL` 或反向代理配置。
- 前端 `VITE_ROUTER_HISTORY=hash`，不需要后端 SPA fallback；`/manager` 与 `/manager/` 都应能返回 `index.html`。
- 前端未带 `Accept-Language` 请求头；后台菜单标题本地化目前由前端 `title_i18n` 处理，动态菜单 `meta.title` 的语言切换行为需后续核对（当前代码直接显示后端下发标题）。
- 旧项目 `internal/framework/response`、旧数据库 schema、旧设计文档均不在本仓，后端从零建表并 seed 初始管理员。
