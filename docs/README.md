# Documentation for `cli-capture`

This documentation follows the Diátaxis structure across tutorials, how-to guides, reference manuals, and architectural explanation. For installation and top-level usage, see the [project README](../README.md).

> **Security notice:** `cli-capture` writes verbatim traffic, including authorization headers, cookies, and full request bodies. Treat saved sessions and exports as secrets.

## Tutorial

Start here for a hands-on walkthrough from launch to export.

- [Capture and inspect your first HTTP traffic](tutorial/first-capture.md)

## How-to guides

Task recipes for specific workflows.

- [How to capture a shell session, aliases, or functions](how-to/capture-shell-and-aliases.md)
- [How to intercept and tamper with live traffic](how-to/intercept-and-tamper-traffic.md)
- [How to replay and fuzz requests with Repeater](how-to/replay-and-fuzz-requests.md)
- [How to export captures and reload sessions](how-to/export-and-reload-sessions.md)
- [How to customize themes, glyphs, and keybindings](how-to/customize-theme-and-keybindings.md)
- [How to filter interception scope and TLS decryption](how-to/filter-scope-and-mitm-policy.md)

## Reference

Exact specifications for flags, config schemas, keybindings, grammar, and formats.

- [CLI flags, environment variables, and files](reference/cli-and-files.md)
- [Configuration reference](reference/configuration.md)
- [Keybindings](reference/keybindings.md)
- [Scope specification grammar](reference/scope-grammar.md)
- [Protocols, Repeater, and export formats](reference/protocols-and-exports.md)

## Explanation

Background concepts and engineering trade-offs.

- [About the cli-capture architecture](explanation/architecture.md)
