# CLI flags, environment variables, and files

Reference specification for the `cli-capture` command-line interface, injected child environment variables, data directory files, and startup log entries.

## Synopsis

```text
cli-capture [flags] -- <command> [args...]
cli-capture [flags]
```

Arguments after `--` specify the target executable and its arguments. When omitted, `cli-capture` launches an interactive `$SHELL`.

## Flags

| Flag | Default | Description |
|---|---|---|
| `-shell` | `false` | Runs the target through `$SHELL -ic` so aliases, shell functions, and rc-file `PATH` entries resolve. |
| `-listen <addr>` | `127.0.0.1:0` | Proxy listen address. Must be a numeric loopback IP, such as `127.0.0.1` or `[::1]`. Port `0` binds an ephemeral local port. |
| `-dir <path>` | `~/.cli-capture` | Data directory storing the CA, sessions, exports, and log file. |
| `-config <files>` | `~/.config/cli-capture/config.json` | Config file paths or preset names. Repeatable and comma-separated. Merges left to right. |
| `-theme <name>` | `dark` | Built-in theme (`dark`, `light`, `high-contrast`, or `none`). Overrides config files. |
| `-scope <specs>` | all flows | Comma-separated specs selecting flows eligible to pause when interception is armed. |
| `-exclude <specs>` | none | Comma-separated specs excluded from pausing. Evaluated before `-scope`. |
| `-mitm <specs>` | all hosts | Comma-separated specs selecting TLS hosts to decrypt. |
| `-no-mitm <specs>` | none | Comma-separated specs tunneled blind without TLS decryption. Still logged as flows. |
| `-load <file>` | none | Preloads a saved JSON capture session into the traffic list at startup. |
| `-leader <key>` | `ctrl+space` | Prefix key for global commands (`ctrl+space`, or `ctrl+a` through `ctrl+z` excluding `ctrl+i` and `ctrl+m`). Overrides `keys.leader` in the configuration. |
| `-transparent <addr>` | disabled | Starts a Linux transparent-redirect listener on `<addr>`, which must be `127.0.0.1` or `[::1]` with a port (requires root and nftables or iptables). It also binds the same port on the other loopback family, because the redirect covers IPv4 and IPv6, and it fails if another process holds that port. |
| `-transparent-uid <uid>` | `-1` | Non-root UID assigned to the target process and matched by transparent redirect rules when `-transparent-apply` is set. |
| `-transparent-apply` | `false` | Installs and removes kernel redirect rules automatically (requires root and rejects UID `0`). Without this flag, redirect commands are logged only. |
| `-version` | `false` | Prints version metadata and exits. |

## Environment variables injected into the target

Only the child target process receives these environment variables.

| Variables | Effect |
|---|---|
| `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY` (and lowercase variants) | Routes client traffic through the local proxy listener. |
| `NO_PROXY` | Cleared so targets do not bypass the proxy silently. |
| `SSL_CERT_FILE`, `CURL_CA_BUNDLE` | Points OpenSSL and `curl` at `ca-bundle.pem`: the local CA plus the system roots. |
| `REQUESTS_CA_BUNDLE` | Points Python `requests` at `ca-bundle.pem`. |
| `NODE_EXTRA_CA_CERTS` | Adds the local CA to the Node.js roots. |
| `GIT_SSL_CAINFO` | Points `git` at `ca-bundle.pem`. |
| `CLI_CAPTURE_ACTIVE=1` | Signals to the child process that capture is active. |

Setting `NO_COLOR` to any non-empty value in the host environment strips terminal colors regardless of theme.

## Data directory files

All runtime artifacts reside under `-dir` (`~/.cli-capture` by default).

| File | Producer | Contents |
|---|---|---|
| `ca.pem` | First run | Local MITM CA certificate. |
| `ca.key` | First run | Private key of the local CA. |
| `ca-bundle.pem` | Every run | The local CA followed by the roots the target would otherwise trust: the file named by the host `SSL_CERT_FILE`, else the system bundle. With `-transparent-apply` it uses the system bundle only. Hosts excluded with `-no-mitm` verify against these roots. |
| `cli-capture.log` | Every run | Startup summary (merged configs, theme, leader, listen address, scope/MITM policy, transparent commands). |
| `session.json` | `Ctrl+Space s` / `:w` | Indented JSON archive of all captured flows and flag states. Reloadable via `-load`. |
| `capture.har` | `Ctrl+Space h` / `:export har` | HAR 1.2 export of all captured flows. |
| `flagged.txt` | `Ctrl+Space f` / `:export flagged` | Plain-text dump of all flagged flows. |
| `flow-<id>.txt` | `s` in detail view | Plain-text dump of one flow. |
| `flow-<id>.curl` | `c` in traffic pane / `:curl` | Runnable `curl` command reproducing one flow. |

## Constraints

- `-listen` rejects any address that is not a numeric loopback IP. `-transparent` accepts only `127.0.0.1` or `[::1]`, because the kernel redirects local traffic to those two addresses only. Hostnames such as `localhost` are rejected too.
- `-transparent-uid` must not be `0` when `-transparent-apply` is enabled.
- With `-transparent-apply`, the data directory must be root-owned and private. The target cannot read it, so `cli-capture` writes public copies of `ca.pem` and `ca-bundle.pem` to a new `/tmp/cli-capture-ca-*` directory (mode 0755, files 0644). The CA variables point there, and the directory is removed on exit.
- Specifying `-scope`, `-exclude`, `-mitm`, or `-no-mitm` multiple times retains only the final value.
- All export files contain unredacted headers, cookies, tokens, and request bodies.

## See also

- [Configuration reference](configuration.md)
- [Scope specification grammar](scope-grammar.md)
- [How to capture a shell session, aliases, or functions](../how-to/capture-shell-and-aliases.md)
