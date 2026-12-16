#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# Trust the custom alint tap before `brew bundle` resolves its formula.
brew tap zeropier/alint
brew trust zeropier/alint
brew bundle --file=Brewfile

vale sync
prek install
