#!/usr/bin/env bash
# Fill in the Homebrew formula and the Scoop manifest for one release.
# Usage: render-manifests.sh <version-without-v> <checksums.txt> <output-dir>
set -euo pipefail

export VERSION="$1"
checksums="$2"
out="$3"
templates="$(cd "$(dirname "${BASH_SOURCE[0]}")/../templates" && pwd)"

for target in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64 windows_amd64 windows_arm64; do
  sum="$(awk -v t="_${target}." 'index($2, t) { print $1 }' "$checksums")"
  if [[ ! "$sum" =~ ^[0-9a-f]{64}$ ]]; then
    echo "Error: no checksum for ${target} in ${checksums}" >&2
    exit 1
  fi
  name="SHA256_$(tr '[:lower:]' '[:upper:]' <<<"$target")"
  export "$name=$sum"
done

mkdir -p "$out"
envsubst < "$templates/homebrew-formula.rb" > "$out/babelart.rb"
envsubst < "$templates/scoop-manifest.json" > "$out/babelart.json"
