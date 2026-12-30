#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:-}" in
  '') set -- server sync ;;
  --web-only) set -- server ;;
  *) echo "用法: sh start.sh [--web-only]" >&2; exit 2 ;;
esac

# 所有编译和分卷解压都在容器内完成。
sh compose.sh build bootstrap "$@"
sh compose.sh run --rm --no-deps bootstrap
sh compose.sh up -d --no-build "$@"
if ! sh compose.sh run --rm --no-deps bootstrap check; then
  sh compose.sh logs --tail 20 server >&2
  exit 1
fi
echo "网站地址 http://$(sh compose.sh port server 8080)/"
