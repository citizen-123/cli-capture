# Keybindings

Default keyboard bindings, vim-style traffic motions, `:` command-line commands, mouse controls, and status area indicators for `cli-capture`.

All bindings below are defaults. The help overlay (`Ctrl+Space ?` from any view, or plain `?` in the traffic list) and the footer hints are generated from the effective keymap, so they show your configured keys.

![Help overlay](../img/13-help-overlay.png)

## Global leader bindings

Prefix every global command with the leader key, `Ctrl+Space` by default. Terminals send `Ctrl+Space` as a NUL byte. The leader works in every view, including editors, prompts, the Repeater, and help. All other keystrokes in the left terminal pane, including `Ctrl+A`, pass directly to the target process. To change the leader, see [Leader](configuration.md#leader-keysleader).

- `Esc` after the leader cancels the pending command.
- An unknown command key after the leader reports an error and does not reach the target or change a draft.
- Pane switches and the help overlay keep editor drafts and focus.

| Key after leader | Action |
|---|---|
| `w` | Switch focus between terminal and traffic panes. |
| `<` / `>` (or `,` / `.`) | Shrink or grow the left terminal pane. |
| `i` / `r` | Toggle request or response interception. |
| `p` | Inspect the active held message, or return to the previous view. |
| `c` | Cancel the active resend or Repeater job. |
| `s` | Save the session to `session.json`. |
| `h` | Export the session to `capture.har`. |
| `f` | Export flagged flows to `flagged.txt`. |
| `m` | Toggle mouse capture (disabling restores native terminal text selection). |
| `?` | Toggle the help overlay. |
| `q` | Quit `cli-capture`. |
| `Ctrl+Space` | Send a literal NUL byte to the target process. Works only when the terminal pane has focus. |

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
| `e` / `f` / `d` | Edit, forward unchanged, or drop the active held message. This can differ from the selected row. |
| `x` | Start a background resend of the selected flow to its origin. |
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

Pressing `:` (or the key bound to `flow.command`) opens the command prompt. Press `Enter` to execute, `Esc` to cancel, or `Ctrl+Q` to quit. Leader commands remain available in the prompt. Unknown commands report an error in the status area. Commands remain available even when equivalent keybindings are unbound.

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
| `:cancel` | none | Cancels the active resend or Repeater job. |
| `:flag` | none | Toggles the flag on the selected flow. |
| `:w` | `:write`, `:save` | Saves the session to `session.json`. |
| `:help` | `:h` | Opens the help overlay. |
| `:q` | `:quit` | Quits `cli-capture`. |

Command aliases apply only after `:` and differ from plain traffic-pane keys (`f` in the traffic pane forwards the held message, while `:f` sets a filter).

## Detail, editor, and Repeater bindings

| Context | Key | Action |
|---|---|---|
| Detail (`enter`) | `j` / `k`, arrows, page keys, mouse wheel | Scroll content. |
| Detail (`enter`) | `v` | Switch between expanded and raw stored display. |
| Detail (`enter`) | `s` | Save the viewed flow to `flow-<id>.txt`. |
| Detail (`enter`) | `esc` / `q` | Return to the traffic list. |
| Editor (`e`) | `Ctrl+S` | Forward the edited message. |
| Editor (`e`) | `Ctrl+L` | Repair HTTP/1 `Content-Length` from the body byte count. |
| Editor (`e`) | `Ctrl+R` | Replace a preserved body with text. |
| Editor (`e`) | `esc` | Close the editor and leave the message held. |
| Editor (`e`) | `Ctrl+Q` | Quit `cli-capture`. |
| Repeater (`R`) | `Tab` | Cycle focus: request, payloads, response. |
| Repeater (`R`) | `Ctrl+O` | Cycle attack mode. |
| Repeater (`R`) | `Ctrl+S` | Start one request or an attack job. |
| Repeater (`R`) | `Ctrl+R` | Replace a preserved request body with text. |
| Repeater (`R`) | `esc` | Close the Repeater without canceling its job. |
| Repeater (`R`) | `Ctrl+Q` | Quit `cli-capture`. |

The detail view wraps its content again after a resize and keeps its scroll position, including a view anchored at the bottom. A notice marks content that the preview abbreviates. Session JSON keeps the complete stored bytes.

## Mouse and status area

With mouse capture enabled (default), clicking switches pane focus and selects flows. Clicking an already-selected flow opens its detail view, and scrolling moves the traffic list or hosted terminal.

The bottom status area shows keyboard focus, the interception chip (`monitor` when disarmed, or `req:on`/`req:off` and `resp:on`/`resp:off` when armed), the help key, and the outcome of the last action. Extra rows appear when needed:

- The **held-message row** shows the held flow, its direction, and the number of queued pauses. Its flow can differ from the selected traffic row.
- The **job row** shows resend or Repeater progress and cancellation, even outside the Repeater.

At narrow widths, the status and byte-count columns take priority over request text. Below 60 columns or 16 rows, `cli-capture` shows a resize notice instead of the panes.

![Narrow detail with bottom anchor](../img/18-detail-narrow-bottom.png)

## See also

- [Configuration reference](configuration.md)
- [How to customize themes, glyphs, and keybindings](../how-to/customize-theme-and-keybindings.md)
- [How to intercept and tamper with live traffic](../how-to/intercept-and-tamper-traffic.md)
