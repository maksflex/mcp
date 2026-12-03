#!/usr/bin/env bash
set -euo pipefail

name="maksflex-mcp_${VERSION}_${GOOS}_${GOARCH}"
bin="maksflex-mcp"
[ "$GOOS" = "windows" ] && bin="maksflex-mcp.exe"

mkdir -p dist "build/$name"
go build -trimpath \
  -ldflags "-s -w -X github.com/maksflex/mcp/internal/app.version=v${VERSION}" \
  -o "build/$name/$bin" ./cmd/maksflex-mcp
cp LICENSE README.md "build/$name/"

if [ "$GOOS" = "windows" ]; then
  (cd build && zip -qr "../dist/$name.zip" "$name")
  archive="dist/$name.zip"
else
  tar -C build -czf "dist/$name.tar.gz" "$name"
  archive="dist/$name.tar.gz"
fi
(cd dist && sha256sum "$(basename "$archive")" > "$(basename "$archive").sha256")
