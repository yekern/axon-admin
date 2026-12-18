# 项目文档索引

> 状态：草稿｜日期：2026-12-18

本仓为小项目，采用 `doc-governance` 的简化映射：架构分析放 `docs/architecture/`，功能文档（需求 + 设计 + 验收 + 任务在同一份）放 `docs/product/<feature>.md`；功能/域数量增长后再拆 `<domain>/` 子目录。规范（`specs/`）、待办与任务（`project/`）、决策（`decisions/`）、证据快照（`reviews/`）、教程（`manual/`）在需要时按规范新建。

## 我要写 X 放哪

| 内容 | 位置 |
|---|---|
| 前端接口/契约/架构事实分析、目录结构与端/域拆分约定 | `docs/architecture/` |
| 一个功能/程序的需求、设计、验收、任务 | `docs/product/<feature>.md` |
| 必须遵守的规范/契约 | `docs/specs/`（待建） |
| 里程碑、任务切片、待办 | `docs/project/`（待建） |
| 不可逆/跨能力决策（ADR） | `docs/decisions/`（待建） |
| 一次性审计/验收证据 | `docs/reviews/<YYYY-MM-DD>-<topic>/`（待建） |
| 操作步骤/运维手册 | `docs/manual/`（待建） |

## 索引

| 文档 | 状态 | 说明 |
|---|---|---|
| [architecture/admin-frontend-api-analysis.md](architecture/admin-frontend-api-analysis.md) | 草稿 | 管理后台前端架构、请求/响应契约、认证流程、动态菜单与 150 个接口调用点清单；后端对接的事实基线 |
| [architecture/project-structure.md](architecture/project-structure.md) | 已确认 | 多端/多域目录结构规划：公用 models/repositories + 共享 services/<domain> + 按端单包 handlers/<port>/*_handler.go、requests/<port>/*_request.go |
| [architecture/demo-environment.md](architecture/demo-environment.md) | 已实现 | `demo` 分支演示环境：`[demo]` 配置开关、登录页示例账号展示与一键填入、DemoSeeder 示例数据、本地与 Docker 部署步骤 |
| [product/admin-backend-integration.md](product/admin-backend-integration.md) | 已确认 | 管理后台前后端对接（程序需求 + 决策 + 设计/验收/任务）：S1 登录闭环、S2 菜单管理 CRUD、S3 用户/角色/组织管理、S4 字典/站点设置/客户端配置、S5 附件/文件管理、S6 存储渠道管理、S7 通知/审计/监控、S8 定时任务/队列/邮件/短信、S9 三方登录/支付渠道及两步验证(2FA)已完成 |
