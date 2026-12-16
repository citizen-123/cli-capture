#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

goreleaser check
goreleaser release --snapshot --clean
