# syntax=docker/dockerfile:1

ARG NODE_IMAGE=node:22-alpine
ARG GO_IMAGE=golang:1.27-alpine
ARG RUNTIME_IMAGE=alpine:3.22

# 1. 构建管理后台(输出 /src/public/manager)
FROM ${NODE_IMAGE} AS web
WORKDIR /src
RUN corepack enable && corepack prepare pnpm@10.20.0 --activate
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY patches ./patches
COPY resources/apps/manager/package.json ./resources/apps/manager/package.json
RUN pnpm install --frozen-lockfile --filter manager...
COPY resources/apps/manager ./resources/apps/manager
RUN pnpm -F manager build

# 2. 构建后端(纯 Go, CGO_ENABLED=0; SQLite 需另行 --cgo 构建)
FROM ${GO_IMAGE} AS builder
ARG VERSION=0.1.0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY app ./app
COPY config ./config
COPY internal ./internal
COPY database ./database
COPY locales ./locales
COPY public ./public
COPY main.go ./
COPY --from=web /src/public/manager ./public/manager
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/axon-admin .

# 3. 运行镜像(非 root; /app/storage 持久化)
FROM ${RUNTIME_IMAGE} AS runtime
ARG VERSION=0.1.0
LABEL org.opencontainers.image.title="axon-admin" \
      org.opencontainers.image.version="${VERSION}"

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S axon \
    && adduser -S -G axon -h /app axon

WORKDIR /app
COPY --from=builder /out/axon-admin /app/axon-admin
COPY --from=web /src/public/manager ./public/manager
COPY public/robots.txt ./public/robots.txt
COPY database/migrations ./database/migrations
COPY locales ./locales
COPY deploy/config.docker.toml ./config.toml
COPY deploy/docker-entrypoint.sh ./docker-entrypoint.sh

RUN chmod +x /app/docker-entrypoint.sh \
    && mkdir -p /app/storage/logs /app/storage/objects /app/storage/tmp \
    && chown -R axon:axon /app

USER axon
EXPOSE 28080
VOLUME ["/app/storage"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:28080/healthz || exit 1

ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["serve"]
