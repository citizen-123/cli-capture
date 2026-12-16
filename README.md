# cli-capture

A split-pane terminal proxy for capturing, inspecting, and tampering with the network traffic of command-line programs.

The **left pane** runs your target CLI in an interactive terminal. The **right pane** displays live HTTP/1.1, HTTP/2, gRPC, and WebSocket traffic so you can pause, edit, drop, replay, and export requests.

```text
┌─ terminal (target) ─────────┐┌─ Traffic (54) ──────────────┐
│ $ gh pr list                ││   done   GET  /user         │
│ ...                         ││ ⚑ done   POST /graphql      │
│                             ││   PAUSED POST /v1/messages  │
│                             ││   active GET  /events/stream│
│                             ││                             │
│                             ││ ▶ POST /v1/messages         │
│                             ││ [e]dit  [f]orward  [d]rop   │
└─────────────────────────────┘└─────────────────────────────┘
 Ctrl+Space ? help · Ctrl+Space w switch pane · Ctrl+Space i intercept
```

Read the [first capture tutorial](docs/tutorial/first-capture.md) or browse the [documentation index](docs/README.md): [how-to guides](docs/README.md#how-to-guides), [reference](docs/README.md#reference), and [architecture](docs/explanation/architecture.md).

![cli-capture split-pane monitor](docs/img/01-overview-split-pane.png)

---

## Overview

Browsers accept proxy settings and custom certificates, while arbitrary command-line tools often do not. `cli-capture` injects proxy and Certificate Authority (CA) variables into the child process environment so traffic routes through a local decrypting proxy. The terminal UI then displays parsed protocols so you can inspect and modify traffic in flight.

Use it to:

- Inspect exact headers, bodies, and gRPC messages sent by a CLI.
- Intercept and edit requests or responses before forwarding.
- Replay requests with Repeater payloads or export them as `curl`, HAR 1.2, or plain text.
- Flag interesting flows and save reloadable JSON sessions.

## Features

- **Capture modes:** proxy-env injection (no elevated privileges) or Linux transparent redirect for programs that ignore `HTTP_PROXY`. Proxy and transparent listeners bind only to loopback addresses.
- **Local TLS MITM:** creates a local CA on first run and generates leaf certificates per SNI for the child process only.
- **Protocol support:** HTTP/1.1, HTTP/2, gRPC, WebSocket, and raw-TCP passthrough fallback.
- **Live tampering:** pause matching messages to edit, forward, or drop them one at a time. WebSocket interception covers both directions, and live frame injection records each successful injection once.
- **Scope rules:** composable include and exclude rules across host, path, method, protocol, and body.
- **Readable bodies:** decodes `gzip`, `deflate`, `br`, and `zstd` responses, formats JSON with syntax highlighting, and shows hex dumps for binary data. Press `v` in the detail view for the raw stored bytes.
- **Triage and export:** filter, flag, sort by status or size, resend to origin, and export to `curl`, HAR 1.2, plain text, or JSON sessions. Loaded sessions appear before new traffic arrives.
- **Cancellable jobs:** resends and Repeater attacks run in the background with visible progress, and `Ctrl+Space c` cancels them from any view.
- **Full terminal emulator:** the left pane runs a VT100/xterm emulator so full-screen TUI targets render cleanly. Ordinary keys, including `Ctrl+A`, reach the target.

---

## Install

### Homebrew (macOS and Linux)

```bash
brew install citizen-123/tap/cli-capture
```

Upgrade later with `brew upgrade cli-capture`.

### With `go install`

Requires **Go 1.26+**. Installs `cli-capture` into `$(go env GOBIN)` (or `$(go env GOPATH)/bin`):

```bash
go install github.com/citizen-123/cli-capture/cmd/cli-capture@latest
```

Confirm the binary is on your `PATH` with `cli-capture -version`.

### Prebuilt release binaries

Download an archive for Linux, macOS, or Windows (`amd64` or `arm64`) from the [Releases page](https://github.com/citizen-123/cli-capture/releases), verify it against `checksums.txt`, and place it on your `PATH`:

```bash
tar -xzf cli-capture_*_linux_amd64.tar.gz
install -m755 cli-capture ~/.local/bin/
cli-capture -version
```

### Verify a release archive

Each release archive and `checksums.txt` are subjects of a GitHub build
provenance attestation. Before extracting an archive, verify its published
checksum and attest both files with a current
[GitHub CLI](https://cli.github.com/):

```bash
# Select the archive for your platform. The archive version omits the tag's `v`.
TAG=v1.2.3
ARCHIVE="cli-capture_${TAG#v}_linux_amd64.tar.gz"
BASE="https://github.com/citizen-123/cli-capture/releases/download/$TAG"

curl -fLO "$BASE/$ARCHIVE"
curl -fLO "$BASE/checksums.txt"
sha256sum --ignore-missing --check checksums.txt

for SUBJECT in "$ARCHIVE" checksums.txt; do
  gh attestation verify "$SUBJECT" \
    --repo citizen-123/cli-capture \
    --predicate-type https://slsa.dev/provenance/v1 \
    --cert-identity-regex '^https://github\.com/citizen-123/cli-capture/\.github/workflows/release\.yml@refs/tags/v.+$' \
    --cert-oidc-issuer https://token.actions.githubusercontent.com
done
```

The checksum command confirms the archive matches the release's published
digest. The attestation loop confirms that exact archive and the checksum file
have SLSA provenance from this repository's `release.yml` GitHub Actions
workflow. Both commands must succeed before using the archive. The macOS
executable is not Apple-code-signed or notarized; do not remove its quarantine
attribute to bypass macOS protections.

### From source

```bash
git clone https://github.com/citizen-123/cli-capture
cd cli-capture
go build -o cli-capture ./cmd/cli-capture
go test -race ./...
```

---

## Quick start

```bash
cli-capture -- curl https://example.com   # capture one command
cli-capture                               # capture a whole $SHELL session
cli-capture -shell -- claude-as alt       # target is a shell alias or function
```

Everything after `--` is the target command and its arguments. With no command, `cli-capture` starts your `$SHELL` interactively and records traffic from commands run inside it. Pass `-shell` when the target is a shell alias or function. On first run, `cli-capture` creates `~/.cli-capture/` for the local CA and runtime files.

Global commands start with the leader key, **`Ctrl+Space`**. Press **`Ctrl+Space ?`** from any view to open the keybinding overlay, and **`Ctrl+Space q`** to quit. See [Keybindings](docs/reference/keybindings.md) and [Configuration reference](docs/reference/configuration.md) for all defaults and customization options.

### Upgrading from the `Ctrl+A` leader

Earlier releases used `Ctrl+A` as the leader. The default leader is now `Ctrl+Space`, which terminals send as a NUL byte, and an ordinary `Ctrl+A` now reaches the target unchanged. To keep the old leader, pass `-leader ctrl+a` for one run or set `"keys": {"leader": "ctrl+a"}` in your configuration file. The flag overrides the file. If your terminal or multiplexer captures `Ctrl+Space`, choose another key such as `-leader ctrl+g`. See [Leader](docs/reference/configuration.md#leader-keysleader) for the accepted keys.

### Removed `-last-match` flag

The `-last-match` flag is gone. Excludes are always evaluated first, so the flag could only let an include override an exclude, which also decrypted hosts passed to `-no-mitm`. Remove it from scripts. Scope results are otherwise unchanged.

### Proxy and CA environment variables

`cli-capture` injects `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, `SSL_CERT_FILE`, `CURL_CA_BUNDLE`, `REQUESTS_CA_BUNDLE`, `NODE_EXTRA_CA_CERTS`, and `GIT_SSL_CAINFO` into the child process only (and clears `NO_PROXY`). See [CLI flags, environment variables, and files](docs/reference/cli-and-files.md) for the full CLI flag and file reference.

### Scope and transparent mode

Use `-scope`, `-exclude`, `-mitm`, and `-no-mitm` with `[!][field:]pattern` specs to control which flows pause or decrypt:

```bash
cli-capture -scope '*.github.com' -exclude 'path:/telemetry' -- gh pr list
cli-capture -no-mitm '*.bank.example' -- some-cli
```

See [Scope specification grammar](docs/reference/scope-grammar.md) and [How to filter interception scope and TLS decryption](docs/how-to/filter-scope-and-mitm-policy.md).

On Linux, binaries that ignore `HTTP_PROXY` can be captured with transparent redirects using a dedicated non-root UID:

```bash
sudo cli-capture -transparent 127.0.0.1:8081 -transparent-uid 1500 -transparent-apply -- ./target
```

See [How to capture a shell session, aliases, or functions](docs/how-to/capture-shell-and-aliases.md) for transparent mode and troubleshooting.

---

## Architecture and known limits

`cli-capture` separates transport capture (`internal/runner`, `internal/proxy`, `internal/transparent`) from protocol parsing (`internal/protocol`) behind a `bubbletea` split-pane UI (`internal/tui`). See [About the cli-capture architecture](docs/explanation/architecture.md) for the component map, data flow, and concurrency model.

Current limits:

- HTTP/2 header editing is not yet supported (body editing only).
- Responses that are not intercepted stream through and show their body once they end.
- The interactive editor is a text field, while binary and protobuf bodies display as hex dumps.
- Targets that pin server certificates cannot be decrypted by a local CA.

## Contributing

Issues, Discussions, and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow, labels, and local test commands.

## License

MIT License. See [LICENSE](LICENSE) for details.
