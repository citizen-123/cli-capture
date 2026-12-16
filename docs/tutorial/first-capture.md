# Capture and inspect your first HTTP traffic

In this tutorial, we will launch `cli-capture` and inspect live HTTPS requests in the detail view. We will also triage the flow list and export a captured flow.

## Prerequisites

- `cli-capture` installed on your `PATH`. See [Install](../../README.md#install).
- `curl` available in your shell.

## 1. Launch `cli-capture` with a target command

1. Start `cli-capture` and pass a `curl` request after `--`:

   ```bash
   cli-capture -- curl -s https://example.com
   ```

   You will see a split-pane terminal window open. The left pane runs `curl` as it would in a normal terminal, and the right pane lists the captured HTTPS request.

   ![Split-pane monitor](../img/01-overview-split-pane.png)

2. Notice that the status bar at the bottom shows `monitor` on the left, which means `cli-capture` is recording traffic without pausing it.
3. Press `Ctrl+Space` followed by `?` to view the built-in keybinding overlay, then press `Esc` to close it.

   `Ctrl+Space` is the leader key. It starts every global command and works in every view. Other keys, including `Ctrl+A`, go to the target in the left pane. If your terminal captures `Ctrl+Space`, quit and relaunch with `-leader ctrl+g`.

   ![Help overlay](../img/13-help-overlay.png)

## 2. Inspect a captured flow

Now let us switch to the traffic pane and inspect a request and response in detail.

1. Press `Ctrl+Space` followed by `w` to move focus to the right pane.
2. Press `j` or `k` to select a flow, then press `Enter` to open the detail view.

   The header shows the HTTP response status separately from the capture state. The expanded view decodes compressed bodies, pretty-prints and highlights JSON, and shows binary bodies as a hex dump.

   ![Flow detail with JSON highlighting](../img/02-flow-detail-json.png)

3. Scroll through the request section with `j` and `k`. Notice that `cli-capture` records outgoing headers and request bodies verbatim.

   ![Request headers and body](../img/03-request-headers-and-body.png)

4. When a response uses `gzip`, `deflate`, `br`, or `zstd` compression, notice that `cli-capture` keeps the original `Content-Encoding` header while showing the decoded body.

   ![Compressed response decoded](../img/04-gzip-decoded-response.png)

5. Press `v` to switch to the raw stored content, then press `v` again to return to the expanded view.
6. Press `Esc` to return to the flow list.

## 3. Filter, flag, and sort flows

When a target sends many requests, we use four keys in the traffic pane to narrow down the list.

1. Press `/` and type a path fragment, then press `Enter`.

   You will see the list narrow to matching flows, and the pane header updates with the matched count.

   ![Filter by path](../img/05-filter-by-path.png)

2. Press `Space` on an interesting row to flag it. Notice that a flag marker appears beside the row.

   ![Flagged flows](../img/06-flag-flows.png)

3. Press `F` to show only flagged flows.

   ![Flagged only](../img/07-flagged-only.png)

4. Press `F` again to restore the full list, then press `o` twice to sort flows by response size from largest to smallest.

   You will see the largest responses move to the top of the list. Each row keeps its protocol, status, and response size visible even when the request text is clipped.

   ![Sort by size](../img/08-sort-by-size.png)

## 4. Export a flow and quit

Let us save our work to disk before closing `cli-capture`.

1. With a flow selected in the traffic pane, press `c` to write a runnable `curl` script to `~/.cli-capture/flow-<id>.curl`.

   The status area shows the written file path.

   ![Export flow as curl](../img/14-export-flow-command.png)

2. Press `Ctrl+Space` followed by `h` to export the full session as HAR 1.2 to `~/.cli-capture/capture.har`.

   ![Export session as HAR](../img/15-export-har.png)

3. Press `Ctrl+Space` followed by `q` to quit `cli-capture`.

   If the target exits early before you finish reading, run `cli-capture` with no arguments to keep an interactive shell open while you run `curl` commands.

## Next steps

- Follow [How to intercept and tamper with live traffic](../how-to/intercept-and-tamper-traffic.md) to pause and edit requests mid-flight.
- Follow [How to replay and fuzz requests with Repeater](../how-to/replay-and-fuzz-requests.md) to modify and resend captured requests.
- Read [Keybindings](../reference/keybindings.md) for the complete keyboard and command-line catalog.
- Read [About the cli-capture architecture](../explanation/architecture.md) to understand how traffic interception and TLS decryption work.
