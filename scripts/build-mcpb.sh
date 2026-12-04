#!/usr/bin/env bash
# Packs a Claude Desktop extension (.mcpb) around one cometbft-mcp binary.
#
#   scripts/build-mcpb.sh VERSION BINARY OUT.mcpb
#
# The manifest is mcpb/manifest.json with the version filled in; the official
# CLI (pinned) validates and packs it. The binary must be built for the
# platform the bundle is meant for (one bundle per macOS architecture).
set -euo pipefail
MCPB_CLI_VERSION=2.1.2

version=$1 binary=$2 out=$3
root=$(cd "$(dirname "$0")/.." && pwd)
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

mkdir -p "$dir/server"
install -m 0755 "$binary" "$dir/server/cometbft-mcp"
cp "$root/docs/logo/icon-512.png" "$dir/icon.png"
cp "$root/LICENSE" "$dir/LICENSE"
jq --arg v "$version" '.version = $v' "$root/mcpb/manifest.json" > "$dir/manifest.json"

npx -y "@anthropic-ai/mcpb@$MCPB_CLI_VERSION" validate "$dir/manifest.json"
npx -y "@anthropic-ai/mcpb@$MCPB_CLI_VERSION" pack "$dir" "$out"
