#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

run_go() {
  go vet ./...
  golangci-lint run
}

run_repo() {
  alint check
}

run_docs() {
  vale .
}

run_shell() {
  shellcheck -S warning scripts/*.sh .github/scripts/*.sh
}

case "${1:-all}" in
  all)
    run_go
    run_repo
    run_docs
    run_shell
    ;;
  go)    run_go ;;
  repo)  run_repo ;;
  docs)  run_docs ;;
  shell) run_shell ;;
  *)
    echo "usage: $0 [all|go|repo|docs|shell]" >&2
    exit 2
    ;;
esac
