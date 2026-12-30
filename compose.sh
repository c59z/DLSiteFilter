#!/bin/sh
set -eu
cd "$(dirname "$0")"
docker info >/dev/null

# 精简版 Docker 可能缺少 Compose 或 Buildx。只在项目内缓存官方插件。
if ! docker compose version >/dev/null 2>&1 || ! docker buildx version >/dev/null 2>&1; then
  config="$PWD/.local/docker-cli"
  plugins="$config/cli-plugins"
  if [ ! -x "$plugins/docker-compose" ] || [ ! -x "$plugins/docker-buildx" ]; then
    mkdir -p "$plugins"
    id=$(docker create docker:29-cli)
    trap 'docker rm "$id" >/dev/null' EXIT
    for tool in docker-compose docker-buildx; do
      docker cp "$id:/usr/local/libexec/docker/cli-plugins/$tool" "$plugins/$tool.tmp"
      chmod +x "$plugins/$tool.tmp"
      mv "$plugins/$tool.tmp" "$plugins/$tool"
    done
    docker rm "$id" >/dev/null
    trap - EXIT
  fi
  # 沿用当前 Docker 引擎，避免更换配置目录后误连其他主机。
  if [ -z "${DOCKER_HOST:-}" ]; then
    DOCKER_HOST=$(docker context inspect --format '{{.Endpoints.docker.Host}}')
    export DOCKER_HOST
  fi
  export DOCKER_CONFIG="$config"
fi
exec docker compose "$@"
