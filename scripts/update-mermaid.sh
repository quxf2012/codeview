#!/usr/bin/env bash
# 下载指定版本的 mermaid（npm 包里的 dist/mermaid.min.js），gzip 后放到
# third_party/mermaid/，随 go:embed 打包进二进制。运行时不访问任何 CDN。
#
# 用法：scripts/update-mermaid.sh [版本号]    # 不写版本号则取 npm 上的 latest
set -euo pipefail

cd "$(dirname "$0")/.."
ver="${1:-}"
if [ -z "$ver" ]; then
  ver=$(curl -fsSL https://registry.npmjs.org/mermaid/latest | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')
fi
[ -n "$ver" ] || { echo "无法获取 mermaid 版本号" >&2; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
echo "下载 mermaid $ver ..."
curl -fsSL "https://registry.npmjs.org/mermaid/-/mermaid-$ver.tgz" -o "$tmp/m.tgz"
tar xzf "$tmp/m.tgz" -C "$tmp" package/dist/mermaid.min.js package/LICENSE

out=third_party/mermaid
mkdir -p "$out"
gzip -9 -n -c "$tmp/package/dist/mermaid.min.js" > "$out/mermaid.min.js.gz"
cp "$tmp/package/LICENSE" "$out/LICENSE"
printf '%s\n' "$ver" > "$out/VERSION"
ls -l "$out"
echo "完成：mermaid $ver。重新 make build 即可。"
