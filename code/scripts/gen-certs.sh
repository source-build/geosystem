#!/usr/bin/env bash
# 生成服务间 gRPC mTLS 证书。
#
# 用法（在仓库根目录执行）：
#   bash code/scripts/gen-certs.sh
#
# 可选环境变量：
#   SAN    证书主题备用名称，默认 "DNS:sourcebuild.cn,DNS:localhost,IP:127.0.0.1"，
#          需包含各服务 YAML 中 gRPC.serverNameOverride 指定的名称。
#   DAYS   证书有效期，默认 3650 天。
#   FORCE  设为 1 时覆盖已存在的证书文件。
#
# 生成的文件（写入每个服务的 keys/ 目录）：
#   ca.crt / server.crt / server.key / client.crt / client.key
set -euo pipefail

SERVICES="authentication gateway geo online sitebuilder system user"
SAN="${SAN:-DNS:sourcebuild.cn,DNS:localhost,IP:127.0.0.1}"
DAYS="${DAYS:-3650}"
FORCE="${FORCE:-0}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

command -v openssl >/dev/null || { echo "错误：未找到 openssl，请先安装。"; exit 1; }

# 1. 自建 CA（所有服务共用）
openssl genrsa -out "$WORK/ca.key" 2048 2>/dev/null
openssl req -x509 -new -nodes -key "$WORK/ca.key" -sha256 -days "$DAYS" \
  -out "$WORK/ca.crt" -subj "/CN=blue-whale-geo-ca" 2>/dev/null

# 2. 为每个服务签发服务端与客户端证书
for svc in $SERVICES; do
  openssl genrsa -out "$WORK/server.key" 2048 2>/dev/null
  openssl req -new -key "$WORK/server.key" -out "$WORK/server.csr" \
    -subj "/CN=$svc" 2>/dev/null
  printf 'subjectAltName=%s\nextendedKeyUsage=serverAuth\n' "$SAN" >"$WORK/server.ext"
  openssl x509 -req -in "$WORK/server.csr" -CA "$WORK/ca.crt" -CAkey "$WORK/ca.key" \
    -CAcreateserial -out "$WORK/server.crt" -days "$DAYS" -sha256 \
    -extfile "$WORK/server.ext" 2>/dev/null

  openssl genrsa -out "$WORK/client.key" 2048 2>/dev/null
  openssl req -new -key "$WORK/client.key" -out "$WORK/client.csr" \
    -subj "/CN=$svc-client" 2>/dev/null
  printf 'extendedKeyUsage=clientAuth\n' >"$WORK/client.ext"
  openssl x509 -req -in "$WORK/client.csr" -CA "$WORK/ca.crt" -CAkey "$WORK/ca.key" \
    -CAcreateserial -out "$WORK/client.crt" -days "$DAYS" -sha256 \
    -extfile "$WORK/client.ext" 2>/dev/null

  dst="$ROOT/service/$svc/keys"
  mkdir -p "$dst"
  for f in ca.crt server.crt server.key client.crt client.key; do
    if [[ -e "$dst/$f" && "$FORCE" != "1" ]]; then
      echo "跳过已存在：$svc/keys/$f（FORCE=1 可覆盖）"
    else
      cp "$WORK/$f" "$dst/$f"
    fi
  done
  echo "已生成：$svc/keys（server SAN: $SAN）"
done

echo "完成。说明：这是开发用自签证书；生产环境建议更换为正式 CA 签发的证书，且私钥不要提交到仓库。"
