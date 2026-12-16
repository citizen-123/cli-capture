# Protocols, Repeater, and export formats

Specification of protocol support, interception edit scope, Repeater template syntax and attack modes, and export file formats.

## Supported protocols and interception edit scope

| Protocol | Interception edit scope | Repeatable |
|---|---|---|
| HTTP/1.1 | Full request or response (headers and body). | Yes |
| HTTP/2 (unary) | Body only, buffered end to end. | Yes |
| gRPC | Body per message in flight (streaming-safe). | Yes |
| WebSocket | Per frame, plus live client-to-server (`n`) and server-to-client (`N`) frame injection. | No |
| Raw TCP | Passthrough capture fallback. | No |

### Protocol constraints

- HTTP/2 header editing is not implemented.
- Observed-only HTTP/2 responses (when response interception is off) stream without buffering and do not store bodies for the detail view.
- Response bodies encoded with `gzip`, `deflate`, `br`, or `zstd` are decompressed for display while retaining the original `Content-Encoding` header.
- The interactive editor is a text field. Binary and protobuf payloads appear as hex dumps in the detail view.

## Repeater variable syntax and attack modes

Placeholders use `{{name}}` syntax in the request URL, header values, or body. Variable names accept letters, digits, `_`, `.`, and `-`, with optional inner whitespace (`{{ name }}`). Undefined variables remain literal `{{name}}` in outgoing requests.

Payload lists are declared one per line in the Repeater payloads pane:

```text
user = ada, grace, alan
role = admin, guest
# Blank lines and comments starting with # are ignored.
```

Values are comma-separated and whitespace-trimmed. Variables without a matching list keep their baseline value.

| Mode | Pairing behavior | Requests sent |
|---|---|---|
| `single` | Sends one request using the first value of each variable without expansion. | `1` |
| `sniper` | Substitutes one variable position at a time while others hold baseline. | Sum of all list lengths |
| `battering-ram` | Places the same payload in every variable position simultaneously. | Length of the first list |
| `pitchfork` | Advances all lists in parallel by index. | Length of the shortest list |
| `cluster-bomb` | Cartesian product across all lists. | Product of all list lengths |

Attack requests execute off the UI thread and stream into the traffic list tagged with their payload values.

## Export formats

All exports write verbatim, unredacted traffic to `-dir` (`~/.cli-capture` by default).

| Format | Default file | Trigger | Scope |
|---|---|---|---|
| JSON session | `session.json` | `Ctrl+A s` / `:w` | Every captured flow and flag state (reloadable with `-load`). |
| HAR 1.2 | `capture.har` | `Ctrl+A h` / `:export har` | Every captured flow in the session. |
| Flagged text | `flagged.txt` | `Ctrl+A f` / `:export flagged` | All flagged flows in the session. |
| Single flow text | `flow-<id>.txt` | `s` in detail view | Only the selected flow. |
| `curl` script | `flow-<id>.curl` | `c` in traffic pane / `:curl` | Request of the selected flow (method, URL, headers, body). |

## See also

- [How to intercept and tamper with live traffic](../how-to/intercept-and-tamper-traffic.md)
- [How to replay and fuzz requests with Repeater](../how-to/replay-and-fuzz-requests.md)
- [How to export captures and reload sessions](../how-to/export-and-reload-sessions.md)
- [About the cli-capture architecture](../explanation/architecture.md)
