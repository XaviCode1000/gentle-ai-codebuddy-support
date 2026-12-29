#!/usr/bin/env bash
# Stage the sandbox image build context (fork binary + host engram binary).
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

out_dir="${SANDBOX_BUILD_DIR:-build/sandbox-context}"
bin_dir="${out_dir}/bin"

rm -rf "$bin_dir"
mkdir -p "$bin_dir"

echo "==> Building gentle-ai-workbuddy (fork build)..."
go build -trimpath -o "${bin_dir}/gentle-ai-workbuddy" ./cmd/gentle-ai

engram_bin="${HOME}/.local/bin/engram"
if [[ ! -x "${engram_bin}" ]]; then
    echo "ERROR: ${engram_bin} not found or not executable" >&2
    exit 1
fi
echo "==> Staging engram from ${engram_bin}..."
install -m 0755 "${engram_bin}" "${bin_dir}/engram"

echo "==> Build context ready at ${out_dir}"
ls -l "${bin_dir}"
