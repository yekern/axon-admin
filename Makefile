SHELL := /bin/sh

VERSION ?= 0.1.0
APP_PORT ?= 28080
E2E_BASE_URL ?= http://127.0.0.1:28080
GO ?= go
PNPM ?= pnpm
AXON ?= axon
COMPOSE ?= docker compose

.DEFAULT_GOAL := help
.PHONY: help dev web-dev build build-linux build-all web-build web-typecheck test test-go test-e2e migrate seed routes check docker-config docker-build docker-up docker-down docker-logs docker-migrate docker-seed clean

help: ## 显示可用命令
	@awk 'BEGIN {FS = ":.*## ";} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev: ## 启动后端服务(依赖本地 MySQL/Redis)
	$(GO) run . serve

web-dev: ## 启动管理后台 Vite 开发服务(代理到 :28080)
	$(PNPM) -F manager dev

build: ## 使用 axon build 打包当前平台二进制到 dist/
	$(AXON) build --version $(VERSION)

build-linux: ## 交叉编译 linux/amd64
	$(AXON) build --targets linux/amd64 --version $(VERSION)

web-build: ## 构建管理后台到 public/manager
	$(PNPM) -F manager build

web-typecheck: ## 前端 TypeScript 类型检查
	$(PNPM) -F manager typecheck

build-all: web-build build ## 先构建前端再打包后端二进制

test-go: ## 运行全部 Go 测试
	$(GO) test ./...

test: test-go ## 默认测试目标(Go 测试)

test-e2e: ## 运行 Playwright E2E(需服务已启动并托管最新 public/manager)
	E2E_BASE_URL=$(E2E_BASE_URL) $(PNPM) -F manager e2e

migrate: ## 执行数据库迁移
	$(GO) run . migrate

seed: ## 执行数据库种子
	$(GO) run . seed

routes: ## 查看路由与权限清单
	$(GO) run . routes:list

check: ## Go 构建 + 测试 + 前端类型检查
	$(GO) build ./...
	$(GO) test ./...
	$(PNPM) -F manager typecheck

docker-config: ## 校验 docker-compose 配置
	$(COMPOSE) config --quiet

docker-build: ## 构建 app 镜像
	$(COMPOSE) build app

docker-up: ## 启动 app + mysql + redis
	APP_PORT=$(APP_PORT) $(COMPOSE) up -d --build

docker-down: ## 停止并移除容器(保留数据卷)
	$(COMPOSE) down

docker-logs: ## 查看 app 日志
	$(COMPOSE) logs -f app

docker-migrate: ## 在 compose 环境执行数据库迁移
	$(COMPOSE) run --rm app migrate

docker-seed: ## 在 compose 环境执行种子(生产需 --force)
	$(COMPOSE) run --rm app seed --force

clean: ## 清理本地构建与测试产物
	rm -rf dist resources/apps/manager/dist resources/apps/manager/test-results resources/apps/manager/playwright-report
