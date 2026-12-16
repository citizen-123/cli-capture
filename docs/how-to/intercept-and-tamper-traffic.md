# How to intercept and tamper with live traffic

This guide shows you how to arm request or response interception and edit a held message before forwarding it. It also covers WebSocket interception and live frame injection.

## Pause and edit an in-flight request or response

Interception starts disabled so traffic records without stalling.

1. Launch `cli-capture` with a scope filter if your target is chatty. Without one, armed interception pauses every message:

   ```bash
   cli-capture -scope 'path:/v1/*' -- some-cli
   ```

2. Press `Ctrl+Space i` to arm request interception, or `Ctrl+Space r` to arm response interception. In the traffic pane, plain `i` and `r` do the same.
3. Wait for an in-scope message. A held-message row appears and names the held flow, the message direction, and how many pauses are queued. A new pause does not move keyboard focus or discard a draft you are editing.

   ![Intercepted paused request](../img/11-intercept-paused.png)

4. Press `Ctrl+Space p` to inspect the held message.
5. Choose an action. The keys act on the **active held message**, not on the selected traffic row:
   - Press `f` to forward it unchanged.
   - Press `d` to drop it.
   - Press `e` to open the editor.
6. In the editor, change the message as needed.

   ![Edit intercepted request](../img/12-intercept-edit-request.png)

7. If you changed an HTTP/1 body size, press `Ctrl+L` to repair `Content-Length`. Normal sends keep the length you wrote, so you can send a deliberately malformed message.
8. Press `Ctrl+S` to forward the edited message, or press `Esc` to close the editor and leave the message held.

Each decision resolves one pause and returns you to the previous view. Later pauses wait in arrival order, and a request and its response on the same flow pause separately. `Ctrl+Space p` or `Esc` also returns from inspection without a decision.

When several pauses are queued, the held-message row can refer to a different flow from the selected row:

![Queued pauses with a different selection](../img/19-none-queued-pauses.png)

## Edit headers without touching the body

An unchanged send forwards the original bytes. A header-only edit keeps the original body, including binary data and line endings. When the editor cannot show a body as text, it displays a marked placeholder instead. To replace that body with text, press `Ctrl+R` and type the new body.

HTTP/2 and gRPC editors change the body only. To change a header, use an HTTP/1.1 flow. To inspect an HTTP/2 response body, arm response interception, because HTTP/2 responses that are not intercepted stream without buffering.

## Intercept WebSocket frames

Request interception holds client-to-server data frames, and response interception holds server-to-client data frames. Both follow the configured scope. Handshake and control frames pass through unchanged.

## Inject a WebSocket frame

1. Select a live WebSocket flow in the traffic pane.
2. Press `n` to inject a frame from client to server, or press `N` to inject a frame from server to client.
3. Enter the frame payload and press `Ctrl+S`.
4. Check the flow detail. A successful injection appears once, with its direction and an injection marker. Any echo from the server is recorded as a separate message.

   ![WebSocket injection history](../img/17-websocket-injection-history.png)

When the session has closed or the write fails, the editor keeps your draft and shows the error, without adding a frame to the capture.

## Related documentation

- [How to filter interception scope and TLS decryption](filter-scope-and-mitm-policy.md)
- [Protocols, Repeater, and export formats](../reference/protocols-and-exports.md)
- [Keybindings](../reference/keybindings.md)
