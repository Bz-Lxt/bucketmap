#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不固定 CPU 架构，跟宿主 arch 走。
PROJECT="gogo-verify-2-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成缺陷复现。
# 镜像基于官方 golang 多架构镜像，不得固定单一 CPU 架构；AMD64 与 ARM64 宿主都必须能跑。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded and service became healthy"
  echo "[ACTUAL] compose up failed or service never became healthy"
  exit 2
fi

# 健康探针必须 HTTP 200，否则视为环境失败。
health=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 http://127.0.0.1:18128/health || true)
if [ "$health" != "200" ]; then
  echo "[EXPECT] /health returns 200 after compose up"
  echo "[ACTUAL] /health returned ${health:-empty} after compose up"
  exit 2
fi

# 段2 只走 HTTP 外部入口复现：先加入一个节点，使 from 真实存在于环上。
# 不在宿主编译或跑测试套件，不读取评判数据。
join=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
  -X POST -H 'Content-Type: application/json' \
  -d '{"node":"alpha","weight":2}' http://127.0.0.1:18128/v1/nodes || true)
if [ "$join" != "201" ]; then
  echo "[EXPECT] POST /v1/nodes returns 201"
  echo "[ACTUAL] POST /v1/nodes returned ${join:-empty}"
  exit 2
fi

# 段3 对外部可观测量断言：迁移到一个不在环上的目标节点。
# 缺陷时该请求会在处理中触发运行时 panic，Go 的 HTTP 服务会捕获并把连接直接关闭，
# 调用方拿不到任何 HTTP 响应（curl 的 http_code 落到 000）；正常实现则返回 404。
body_file="$(mktemp)"
code=$(curl -s -o "$body_file" -w '%{http_code}' --max-time 6 \
  "http://127.0.0.1:18128/v1/migrate?from=alpha&to=ghost" || true)
rm -f "$body_file"

if [ "$code" = "000" ]; then
  echo "[EXPECT] GET /v1/migrate?from=alpha&to=ghost returns an HTTP response (no panic)"
  echo "[ACTUAL] GET /v1/migrate?from=alpha&to=ghost returned no response (http_code ${code:-empty}, connection closed)"
  exit 1
fi

# 拿到任意 HTTP 响应都说明请求被正常处理，缺陷不复现（已修复或基线干净）。
echo "[EXPECT] GET /v1/migrate?from=alpha&to=ghost returns an HTTP response (no panic)"
echo "[ACTUAL] GET /v1/migrate?from=alpha&to=ghost returned http_code ${code:-empty}"
exit 0
