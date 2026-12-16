# How to export captures and reload sessions

This guide shows you how to save flows as `curl` commands, HAR 1.2 archives, plain-text summaries, or reloadable JSON sessions.

> **Security notice:** exports contain verbatim `Authorization` headers, cookies, session tokens, and full request bodies with no redaction. Review files before sharing them.

## Export captured flows

Export files are written to the data directory (`~/.cli-capture` by default, or the path passed to `-dir`).

1. To export one flow as a runnable `curl` command, select it in the traffic pane and press `c` (or run `:curl`). `cli-capture` writes `flow-<id>.curl`.

   ![Export flow as curl](../img/14-export-flow-command.png)

2. To export one flow as plain text, open it with `Enter` and press `s`. `cli-capture` writes `flow-<id>.txt`.
3. To export all flagged flows as plain text, flag rows with `Space` and press `Ctrl+Space f` (or run `:export flagged`). `cli-capture` writes `flagged.txt`.
4. To export the entire capture as HAR 1.2 for browser devtools, press `Ctrl+Space h` (or run `:export har`). `cli-capture` writes `capture.har`.

   ![Export session as HAR](../img/15-export-har.png)

5. Check the status area to confirm the written path.

## Save and reload a JSON session

1. Press `Ctrl+Space s` (or run `:w`) to save every flow and its flag state to `~/.cli-capture/session.json`. Session JSON keeps the complete stored bytes of every flow, including binary bodies that the text exports describe only by size.
2. Start a later run with `-load` pointing to that file:

   ```bash
   cli-capture -load ~/.cli-capture/session.json -- some-cli
   ```

3. Verify the saved rows appear in the traffic list with their flags intact. Loaded rows appear immediately, before new traffic arrives, and support detail, filtering, sorting, exporting, and resending alongside newly captured traffic.

## Related documentation

- [Protocols, Repeater, and export formats](../reference/protocols-and-exports.md)
- [CLI flags, environment variables, and files](../reference/cli-and-files.md)
- [Keybindings](../reference/keybindings.md)
