# How to filter interception scope and TLS decryption

This guide shows you how to restrict which flows pause when interception is armed and control which TLS hosts are decrypted or tunneled blind.

## Build an interception allowlist or denylist

Scope filters control which flows pause after you arm interception with `Ctrl+Space i` or `Ctrl+Space r`. Every request handled by the proxy still records in the list.

1. To pause only matching flows (allowlist), pass `-scope` with comma-separated specs:

   ```bash
   cli-capture -scope '*.github.com' -exclude 'path:/telemetry' -- gh pr list
   ```

   Excludes evaluate before includes, so `-exclude` overrides overlapping `-scope` matches.

2. To pause everything except specific endpoints (denylist), pass only `-exclude`:

   ```bash
   cli-capture -exclude 'path:/health,host:metrics.example.com' -- some-cli
   ```

3. Combine multiple specs into one comma-separated flag value. Passing `-scope` twice keeps only the second flag.
4. If you want later rules to override earlier rules instead of first-match-wins, add `-last-match`.

## Control which TLS hosts are decrypted

1. To exclude sensitive or certificate-pinned hosts from TLS decryption while still logging connection metadata, pass `-no-mitm`:

   ```bash
   cli-capture -no-mitm '*.bank.example' -- some-cli
   ```

2. To decrypt only selected hosts and tunnel all other TLS connections blind, pass `-mitm`:

   ```bash
   cli-capture -mitm 'api.example.com' -- some-cli
   ```

3. Check `~/.cli-capture/cli-capture.log` after startup to confirm the resolved `intercept scope:` and `mitm policy:` lines match your rules.

## Related documentation

- [Scope specification grammar](../reference/scope-grammar.md)
- [How to intercept and tamper with live traffic](intercept-and-tamper-traffic.md)
- [CLI flags, environment variables, and files](../reference/cli-and-files.md)
