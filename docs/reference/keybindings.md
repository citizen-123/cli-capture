# Keybindings

Default keyboard bindings, vim-style traffic motions, `:` command-line commands, mouse controls, and status bar indicators for `cli-capture`.

All bindings below are defaults generated into the `?` help overlay from the active keymap.

![Help overlay](../img/13-help-overlay.png)

## Global leader bindings

Prefix every global command with the leader key (`Ctrl+A` by default). All other keystrokes in the left terminal pane pass directly to the target process.

| Key after leader | Action |
|---|---|
| `w` | Switch focus between terminal and traffic panes. |
| `<` / `>` | Shrink or grow the left terminal pane. |
| `i` / `r` | Toggle request or response interception. |
| `s` | Save the session to `session.json`. |
| `h` | Export the session to `capture.har`. |
| `f` | Export flagged flows to `flagged.txt`. |
| `m` | Toggle mouse capture (disabling restores native terminal text selection). |
| `?` | Toggle the help overlay. |
| `q` | Quit `cli-capture`. |
| `Ctrl+A` | Send a literal `Ctrl+A` to the target process. |

## Traffic pane bindings

Keys in the right traffic pane don't require a leader prefix.

| Key | Action |
|---|---|
| `j` / `k` (or `↓` / `↑`) | Move selection up or down. |
| `space` | Flag or unflag the selected flow. |
| `F` | Toggle flagged-only filter. |
| `o` | Cycle sort order: none, status ascending, size descending. |
| `/` | Open case-insensitive substring filter (host, method, path, status, protocol). |
| `:` | Open the command line in the traffic pane. |
| `}` / `{` | Jump to the next or previous host group. |
| `enter` | Open the detail view for the selected flow. |
| `i` / `r` | Toggle request or response interception. |
| `e` / `f` / `d` | On a `PAUSED` flow: edit, forward unchanged, or drop. |
| `x` | Resend the selected flow to its origin. |
| `R` | Open the selected flow in the Repeater. |
| `c` | Export the selected flow as `flow-<id>.curl`. |
| `n` / `N` | Inject a WebSocket frame (client to server / server to client). |
| `?` | Toggle the help overlay. |

## Vim-style motions

Built-in traffic pane motions operate on unclaimed keys only and never forward to the target pane.

| Keys | Behavior |
|---|---|
| `{count}` | Repeats the next movement or host-jump binding (such as `5j`, `3k`, `2}`). |
| `gg` / `G` | Jumps to the first or last flow. |
| `{count}G`, `{count}gg` | Jumps to row `{count}` (such as `12G`, `5gg`). |
| `esc` | Discards a pending count or lone `g`. |

Host groups for `}` and `{` match TLS SNI when present and otherwise the requested hostname without its port. Pending motion prefixes appear in the traffic pane header and clear whenever focus leaves the traffic list. Rebinding or disabling `g`, `G`, or digits removes the corresponding motion rows from `?`.

## Command line (`:`)

Pressing `:` (or the key bound to `flow.command`) opens the command prompt. Press `Enter` to execute, `Esc` to cancel, or `Ctrl+Q` to quit. Commands remain available even when equivalent keybindings are unbound.

```text
:filter /v1/users
:sort size
:export har
```

| Command | Aliases | Behavior |
|---|---|---|
| `:filter <query>` | `:f` | Sets the flow filter. Omitting `<query>` clears the filter. |
| `:sort none\|status\|size` | none | Sets the sort order of the traffic list. |
| `:export har\|flagged` | `:har` (for HAR) | Writes `capture.har` or `flagged.txt` to disk. |
| `:flagged` | `:only` | Toggles flagged-only view (same as `F`). |
| `:curl` | `:y` | Writes the selected flow to `flow-<id>.curl`. |
| `:resend` | `:x` | Resends the selected flow to its origin. |
| `:flag` | none | Toggles the flag on the selected flow. |
| `:w` | `:write`, `:save` | Saves the session to `session.json`. |
| `:help` | `:h` | Opens the help overlay. |
| `:q` | `:quit` | Quits `cli-capture`. |

Command aliases apply only after `:` and differ from plain traffic-pane keys (`f` in the traffic pane forwards a `PAUSED` flow, while `:f` sets a filter).

## Detail, editor, and Repeater bindings

| Context | Key | Action |
|---|---|---|
| Detail (`enter`) | `j` / `k` | Scroll content. |
| Detail (`enter`) | `s` | Save the viewed flow to `flow-<id>.txt`. |
| Detail (`enter`) | `esc` / `q` | Return to the traffic list. |
| Editor (`e`) | `Ctrl+S` | Forward the edited bytes. |
| Editor (`e`) | `Ctrl+L` | Recalculate `Content-Length` to match the body. |
| Editor (`e`) | `esc` | Cancel editing and keep the flow paused. |
| Repeater (`R`) | `Tab` | Cycle focus: request, payloads, response. |
| Repeater (`R`) | `Ctrl+O` | Cycle attack mode. |
| Repeater (`R`) | `Ctrl+S` | Send single request or run the attack. |
| Repeater (`R`) | `esc` | Close the Repeater. |

## Mouse and status bar

With mouse capture enabled (default), clicking switches pane focus and selects flows. Clicking an already-selected flow opens its detail view, and scrolling moves the traffic list or hosted terminal.

The bottom status bar displays the interception chip on the left (`monitor` when disarmed, or `req:on`/`req:off` and `resp:on`/`resp:off` when armed) and the outcome of the last action on the right.

## See also

- [Configuration reference](configuration.md)
- [How to customize themes, glyphs, and keybindings](../how-to/customize-theme-and-keybindings.md)
- [How to intercept and tamper with live traffic](../how-to/intercept-and-tamper-traffic.md)
