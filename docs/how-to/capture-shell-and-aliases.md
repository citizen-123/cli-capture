# How to capture a shell session, aliases, or functions

This guide shows you how to monitor an interactive shell session and launch targets defined as shell aliases or functions. It also covers troubleshooting when traffic doesn't appear.

## Capture an interactive shell session

1. Launch `cli-capture` with no command arguments:

   ```bash
   cli-capture
   ```

2. Run commands inside the left terminal pane as usual. Every child process inherits the proxy and CA environment variables.
3. Exit the shell with `exit` or `Ctrl+D` to close `cli-capture`.

## Launch a shell alias or function

Named targets after `--` run directly via `exec`, which resolves only executables on `PATH`. If your target is an alias or shell function, run it through an interactive shell instead.

1. Pass `-shell` before `--`:

   ```bash
   cli-capture -shell -- claude-as alt
   ```

2. Confirm the command runs in the left pane and traffic appears in the right pane. Some interactive shells print an extra prompt line before the target output when `-shell` is active.

## Capture binaries that ignore proxy environment variables (Linux)

Statically linked binaries and raw-socket clients ignore `HTTP_PROXY`. On Linux with root access, use transparent capture with a dedicated non-root UID for the target.

1. Pick an existing non-root UID dedicated to the target (such as `1500`).
2. Start `cli-capture` with `-transparent`, `-transparent-uid`, and `-transparent-apply`:

   ```bash
   sudo cli-capture -transparent 127.0.0.1:8081 -transparent-uid 1500 -transparent-apply -- ./target
   ```

   If you prefer to install nftables or iptables rules yourself, omit `-transparent-apply` and copy the redirect commands from `~/.cli-capture/cli-capture.log`.

3. Verify flows appear in the traffic pane and confirm redirect rules are cleaned up on exit.

A run killed with `kill -9` or by the out-of-memory killer leaves its rules in place. The next run logs each leftover `cli_capture_*` name. With no other run active, remove them:

```bash
sudo nft delete table ip cli_capture_<hex>
sudo nft delete table ip6 cli_capture_<hex>
# or, with iptables (repeat with ip6tables):
sudo iptables -t nat -D OUTPUT -j cli_capture_<hex>
sudo iptables -t nat -F cli_capture_<hex>
sudo iptables -t nat -X cli_capture_<hex>
```

## Diagnose missing traffic

1. Inspect `~/.cli-capture/cli-capture.log` for the proxy listen address, effective scope and MITM policy, and any startup errors.
2. If the target ignores `HTTP_PROXY` or `SSL_CERT_FILE`, switch to transparent mode on Linux.
3. If the target pins server certificates, TLS decryption fails by design because certificate pinning rejects synthetic leaf certificates. Add the host to `-no-mitm` to tunnel it blind while keeping flow metadata.

## Related documentation

- [CLI flags, environment variables, and files](../reference/cli-and-files.md)
- [How to filter interception scope and TLS decryption](filter-scope-and-mitm-policy.md)
- [About the cli-capture architecture](../explanation/architecture.md)
