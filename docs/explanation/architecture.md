# About the cli-capture architecture

A web browser accepts an explicit proxy configuration, while an arbitrary command-line program does not. This page explains why `cli-capture` separates transport capture from protocol parsing, why it supports both environment-based and transparent capture, and how its TLS and concurrency designs fit together.

## Separating transport capture from protocol parsing

Capturing traffic from unmodified binaries involves two distinct problems: getting bytes off the wire (transport capture) and interpreting those bytes as HTTP, HTTP/2, gRPC, or WebSocket messages (protocol parsing). `cli-capture` keeps those two layers strictly orthogonal so that adding support for another protocol requires only a new `protocol.Protocol` type and registration call, rather than changes to the proxy listener or terminal UI.

## Transport capture trade-offs

`cli-capture` layers its capture strategies from most portable to most invasive because no mechanism works for every binary without trade-offs:

| Mode | Mechanism | Privileges |
|---|---|---|
| `proxy-env` | Inject `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, and CA variables into child | None |
| `socks` | SOCKS5 listener via `ALL_PROXY` (interface ready) | None |
| `transparent` | Linux nftables or iptables redirect with `SO_ORIGINAL_DST` | `CAP_NET_ADMIN` |

The `proxy-env` mode is the default because it doesn't require elevated privileges and modifies only the child process environment. It covers standard HTTP clients such as `curl`, Go `net/http`, Python `requests`, and Node.js. Its limitation is that statically linked binaries, raw-socket clients, and programs that ignore proxy variables bypass it.

Transparent mode solves that gap on Linux because kernel-level redirects capture TCP traffic from the target UID regardless of whether the binary honors environment variables. Installing redirect rules requires root privileges (`CAP_NET_ADMIN`) and a dedicated non-root UID for the target so the proxy's own upstream sockets do not loop back into the redirect rule. Both modes use the same `Interceptor` interface, so the UI and protocol parsers stay unaware of how a connection arrived.

## Why TLS interception uses a per-launch local CA

Decrypting HTTPS traffic requires a man-in-the-middle Certificate Authority (CA). On first run, `cli-capture` generates a local CA certificate in `~/.cli-capture/ca.pem` and its private key in `~/.cli-capture/ca.key`. For each intercepted TLS connection, the proxy generates and caches a leaf certificate matching the requested SNI, signed by that local CA.

The target process accepts certificates from the local CA because `cli-capture` injects client-specific trust variables (`SSL_CERT_FILE`, `CURL_CA_BUNDLE`, `REQUESTS_CA_BUNDLE`, `NODE_EXTRA_CA_CERTS`, and `GIT_SSL_CAINFO`) into the child environment only. Nothing in the host operating system's global trust store changes. The deliberate boundary of this model is certificate pinning: binaries that pin a specific server key or read only the OS trust store refuse the synthetic leaf certificate by design. Hosts that must not be decrypted can still be tunneled blind via `-no-mitm`.

## Security boundaries

A capture holds credentials and request bodies in plain text, so `cli-capture` limits who can reach the proxy and how much it keeps.

- **Loopback-only listeners.** The proxy and transparent listeners accept only a numeric loopback address. Another machine on the network cannot use the proxy or read the traffic it decrypts. Hostnames are rejected because a name can resolve to a different address between the check and the bind.
- **Retention budgets.** Byte budgets apply per message, per flow, and to the whole capture, which keeps at most 2,048 flows. Traffic beyond a budget still reaches its destination, but the stored copy is cut and marked truncated, and the oldest flows are dropped first. This keeps a long or hostile stream from exhausting memory. `-load` applies the same budgets to session files. See [Capture retention limits](../reference/protocols-and-exports.md#capture-retention-limits) for the values.
- **Public CA copies in transparent mode.** With `-transparent-apply`, `cli-capture` runs as root and keeps its data directory root-owned and private, while the target runs as an unprivileged UID. The target cannot read that directory. `cli-capture` instead writes the public certificate and the trust bundle to a new temporary directory any user can read. The CA variables point there, and the directory is removed on exit. The target never gains access to the CA private key or the rest of the data directory. Plain paths keep working in processes the target starts, unlike inherited descriptors, which tools such as Python `subprocess` close.

## Two post-TLS protocol paths

After TLS termination, the proxy inspects the negotiated ALPN protocol and selects one of two paths:

- **`h2` connections** pass through `serveH2`, bridging Go's `http2.Server`, `ReverseProxy`, and `http2.Transport`. This request-and-response bridge keeps HTTP/2 multiplexing and streaming gRPC frames intact without blocking unrelated streams.
- **All other connections** pass through the byte-level `bridge` path (`Protocol.Handle`), which detects HTTP/1.1, WebSocket upgrades, and falls back to raw TCP passthrough so unrecognized traffic is never dropped.

Responses that are not intercepted stream directly on both paths, and a bounded copy of the body is kept for the flow. Only intercepted responses are buffered, because the editor needs the whole body. HTTP/2 header modification is not yet wired into the editor.

## Component map and data flow

```text
cmd/cli-capture         entrypoint, flags, wiring
internal/runner         PTY-hosted target process and env injection
internal/terminal       VT emulator (vt10x) behind an Emulator interface
internal/proxy          HTTP CONNECT proxy, TLS MITM, and HTTP/2 bridge
internal/proxy/ca       CA generation and on-the-fly leaf signing
internal/transparent    Linux SO_ORIGINAL_DST and nftables/iptables redirect
internal/protocol       byte-level parsers (HTTP/1.1, HTTP/2, gRPC, WebSocket, TCP)
internal/capture        Flow/Message model, thread-safe Store, session save/load
internal/intercept      pause/edit queue and live-session registry
internal/scope          composable match engine (field, strategy, include/exclude)
internal/replay         resend captured HTTP/gRPC flows to origin
internal/export         curl, HAR 1.2, and plain-text rendering
internal/tui            bubbletea split-pane UI, editor, and keymaps
```

```text
target CLI ──stdin/stdout──▶  [PTY]  ──▶ terminal buffer ──▶ LEFT pane
     │
     └── socket ──▶ [proxy listener] ──▶ Interceptor
                          │
                          ├─ TLS? ──▶ ca.LeafFor(sni) ──▶ MITM
                          ├─ protocol.Detect(bytes) ──▶ parse into Flow
                          ├─ intercept.Rules match? ──▶ pause (StatusPending)
                          │        └─▶ user edits in RIGHT pane ──▶ resume
                          └─ forward upstream ──▶ capture.Store ──▶ RIGHT pane
```

## Concurrency model

`cli-capture` isolates network I/O from terminal rendering so that a paused or slow connection never freezes the UI:

- The proxy spawns one goroutine per accepted connection.
- `capture.Store` guards shared flow state with a mutex and emits change events on a channel.
- The `bubbletea` program consumes store events as `tea.Msg` values, preserving a single-writer UI loop where rendering code never mutates proxy internals directly.
- When interception pauses a message, the intercept queue blocks only that connection's handler goroutine until the user forwards, edits, or drops it. Later pauses queue in arrival order, and the UI acts on one held message at a time without moving keyboard focus.
- Resends and Repeater attacks run on one background worker with a cancellable context. The worker reports progress to the UI as messages. The UI loop never waits on the network. On quit, `cli-capture` cancels the worker and waits for it to exit.

## Why `-shell` leaves the command name unquoted

Launching a named target directly via `exec` searches only `PATH`, so shell aliases and functions fail to start. Running with `-shell` invokes `$SHELL -ic` instead so the shell loads its rc file. `cli-capture` quotes the target's arguments to preserve them literally, while leaving the command name unquoted on purpose. In `zsh`, quoting any character of a command word disables alias expansion, which would break aliases while functions continued to work.

## Related documentation

- [Capture and inspect your first HTTP traffic](../tutorial/first-capture.md)
- [CLI flags, environment variables, and files](../reference/cli-and-files.md)
- [Scope specification grammar](../reference/scope-grammar.md)
- [Protocols, Repeater, and export formats](../reference/protocols-and-exports.md)
