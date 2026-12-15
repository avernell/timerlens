#!/usr/bin/env bash
# Build local release candidates; never uploads or installs anything.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
export LC_ALL=C TZ=UTC
version=$(sed -n 's/^const Version = "\([^"]*\)"$/\1/p' internal/cli/cli.go)
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$ ]]
out=${1:-dist}
mkdir -p -- "$out"
out=$(cd -- "$out" && pwd -P)
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
for arch in amd64 arm64; do
  name="timerlens-v${version}-linux-${arch}"
  mkdir -p "$stage/$name"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=false -o "$stage/$name/timerlens" ./cmd/timerlens
  cp README.md LICENSE "$stage/$name/"
  chmod 755 "$stage/$name/timerlens"
  chmod 644 "$stage/$name/README.md" "$stage/$name/LICENSE"
  tar --sort=name --mtime='@0' --owner=0 --group=0 --numeric-owner -C "$stage" -cf - "$name" | gzip -n > "$out/$name.tar.gz"
done
(cd "$out" && sha256sum "timerlens-v${version}-linux-amd64.tar.gz" "timerlens-v${version}-linux-arm64.tar.gz" > SHA256SUMS)
