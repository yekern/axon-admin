#!/bin/sh
set -eu

# 非显式 migrate 命令时先执行迁移，再运行传入命令(默认 serve)
if [ "${1:-}" != "migrate" ]; then
  /app/axon-admin migrate
fi

exec /app/axon-admin "$@"
