# Protocols, Repeater, and export formats

Specification of protocol support, interception edit scope, Repeater template syntax and attack modes, and export file formats.

## Supported protocols and interception edit scope

| Protocol | Interception edit scope | Repeatable |
|---|---|---|
| HTTP/1.1 | Full request or response (headers and body). | Yes |
| HTTP/2 (unary) | Body only, buffered end to end. | Yes |
| gRPC | Body per message in flight (streaming-safe). | Yes |
| WebSocket | Data-frame payload per frame. Request interception holds client-to-server frames and response interception holds server-to-client frames. Live injection with `n` (client to server) and `N` (server to client). | No |
| Raw TCP | Passthrough capture fallback. | No |

### Protocol constraints

- HTTP/2 header editing is not implemented. HTTP/2 and gRPC editors change the body only.
- WebSocket handshake and control frames are not intercepted.
- HTTP/1.1 and HTTP/2 responses that are not intercepted stream to the client as they arrive, so server-sent events and long polls stay live. The detail view shows the body (up to 4 MiB) once the response ends.
- Response bodies encoded with `gzip`, `deflate`, `br`, or `zstd` are decompressed for display while retaining the original `Content-Encoding` header.
- The interactive editor is a text field. Binary and protobuf payloads appear as hex dumps in the detail view.
- An unchanged send forwards the original bytes, and a header-only edit keeps the original body. A body the editor cannot show as text appears as a marked placeholder until `Ctrl+R` replaces it.
- A normal send does not repair `Content-Length`. `Ctrl+L` sets HTTP/1 `Content-Length` from the body byte count.

## Repeater variable syntax and attack modes

Placeholders use `{{name}}` syntax in the request URL, header values, or body. Variable names accept letters, digits, `_`, `.`, and `-`, with optional inner whitespace (`{{ name }}`). Undefined variables remain literal `{{name}}` in outgoing requests.

Payload lists are declared one per line in the Repeater payloads pane:

```text
user = ada, grace, alan
role = admin, guest
# Blank lines and comments starting with # are ignored.
```

Values are comma-separated and whitespace-trimmed. Variables without a matching list keep their baseline value.

| Mode | Pairing behavior | Planned requests |
|---|---|---|
| `single` | Sends one request using the first value of each variable without expansion. | `1` |
| `sniper` | Substitutes one variable position at a time while others hold baseline. | Sum of all list lengths |
| `battering-ram` | Places the same payload in every variable position simultaneously. | Length of the first list |
| `pitchfork` | Advances all lists in parallel by index. | Length of the shortest list |
| `cluster-bomb` | Cartesian product across all lists. | Product of all list lengths |

The Repeater shows the planned request count before it starts. A count that overflows reports an error before expansion.

### Manual jobs

Resends (`x`, `:resend`) and Repeater sends share one manual job slot. A second start while a job runs reports the active job. Jobs execute off the UI thread, and each successful request becomes a flow tagged with its payload values. The job row reports planned, attempted, successful, failed, and canceled requests, and remains on screen after the Repeater closes. `Ctrl+Space c` or `:cancel` cancels the job. Quitting cancels the job and waits for it to stop.

## Export formats

All exports write verbatim, unredacted traffic to `-dir` (`~/.cli-capture` by default).

| Format | Default file | Trigger | Scope |
|---|---|---|---|
| JSON session | `session.json` | `Ctrl+Space s` / `:w` | Every captured flow and flag state with complete stored bytes (reloadable with `-load`). |
| HAR 1.2 | `capture.har` | `Ctrl+Space h` / `:export har` | Every captured flow in the session. |
| Flagged text | `flagged.txt` | `Ctrl+Space f` / `:export flagged` | All flagged flows in the session. |
| Single flow text | `flow-<id>.txt` | `s` in detail view | Only the selected flow. |
| `curl` script | `flow-<id>.curl` | `c` in traffic pane / `:curl` | Request of the selected flow (method, URL, headers, body). |

### Export content details

- Session JSON keeps complete stored bodies and raw bytes, regardless of detail-view preview limits. WebSocket entries keep direction, opcode, timestamp, payload bytes, and an injection marker.
- Text exports (`flow-<id>.txt`, `flagged.txt`) include decoded text bodies and mark injected WebSocket frames with `[injected]`. Binary bodies appear only as a byte count, so use session JSON to keep them.
- `-load` rejects a session file of 1 GiB or more, or one that exceeds the capture retention limits below.
- Saving refuses a session that would reach 1 GiB and keeps the previous file.

## Capture retention limits

`cli-capture` bounds how much traffic it keeps in memory. Traffic beyond a limit still reaches its destination. Only the stored copy is cut.

| Limit | Value | When exceeded |
|---|---|---|
| Body per message (wire and decoded) | 4 MiB each | The stored body is cut and the message is marked truncated. |
| Headers per message | 64 KiB | Extra headers are not stored and the message is marked truncated. |
| WebSocket frame or gRPC message | 1 MiB | The frame passes through unchanged and cannot be edited. WebSocket flows record only its size, and intercepted gRPC streams skip it. |
| Streaming messages per flow | 1,024 | Later gRPC or WebSocket messages pass through without being stored. |
| Stored bytes per flow | 16 MiB | Message data is cut to fit and the flow is marked truncated. |
| Flows in the capture | 2,048 | The oldest flows are dropped from the list. |
| Stored bytes across all flows | 64 MiB | The oldest flows are dropped until the total fits. |

## See also

- [How to intercept and tamper with live traffic](../how-to/intercept-and-tamper-traffic.md)
- [How to replay and fuzz requests with Repeater](../how-to/replay-and-fuzz-requests.md)
- [How to export captures and reload sessions](../how-to/export-and-reload-sessions.md)
- [About the cli-capture architecture](../explanation/architecture.md)
