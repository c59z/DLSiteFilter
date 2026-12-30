#!/bin/sh
set -eu

if [ "${1:-}" = check ]; then
  for attempt in $(seq 1 30); do
    if wget -q -T 3 -t 1 -O - http://server:8080/api/info | grep -q '"state":"success"'; then
      echo 'Web 服务已就绪'
      exit 0
    fi
    sleep 1
  done
  echo 'Web 服务未就绪，请检查 server 日志' >&2
  exit 1
fi

cd /data
files='works.sqlite genre_table.json genre_vec.json workformat.json'
if [ -e CURRENT ]; then
  echo '沿用已发布的数据库版本'
  exit 0
fi
if [ -n "$(ls -A)" ]; then
  for file in $files; do
    if [ ! -s "$file" ]; then
      echo "数据目录非空且缺少 $file，已停止初始化，请检查数据库挂载。" >&2
      exit 1
    fi
  done
  echo '沿用已有数据库'
  exit 0
fi

archive=/demo/database-2026-12-27.zip
for part in /demo/database-2026-12-27.z01 /demo/database-2026-12-27.z02 "$archive"; do
  [ -s "$part" ] || { echo "缺少展示库分卷 $part" >&2; exit 1; }
done
# 独占初始化目录，整套解压成功后再移入数据目录。
mkdir .bootstrap
trap 'rm -rf /data/.bootstrap' EXIT
7zz e -o.bootstrap -y -bso0 "$archive" 'database-2026-12-27/database/*'
for file in $files; do
  [ -s ".bootstrap/$file" ] || { echo "展示库缺少 $file" >&2; exit 1; }
done
for file in $files; do
  mv -n ".bootstrap/$file" "$file"
done
echo '已导入展示数据库'
