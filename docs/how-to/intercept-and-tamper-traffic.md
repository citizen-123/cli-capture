# How to intercept and tamper with live traffic

This guide shows you how to arm request or response interception and edit raw HTTP bytes before forwarding. It also covers live WebSocket frame injection.

## Pause and edit an in-flight request or response

Interception starts disabled so traffic records without stalling.

1. Launch `cli-capture` with a scope filter if your target is chatty:

   ```bash
   cli-capture -scope 'path:/v1/*' -- some-cli
   ```

2. Switch to the traffic pane (`Ctrl+A w`) and arm interception: press `i` (or `Ctrl+A i`) for requests, or `r` (or `Ctrl+A r`) for responses. The status bar changes from `monitor` to `req:on resp:off` (or `resp:on`).
3. Wait for a matching flow to stop with status `PAUSED`. Other connections and the left terminal pane continue running.

   ![Intercepted paused request](../img/11-intercept-paused.png)

4. Choose an action on the paused flow:
   - Press `f` to forward it unchanged.
   - Press `d` to drop it.
   - Press `e` to open the raw-bytes editor.
5. In the editor, modify the method, path, headers, or body as needed.

   ![Edit intercepted request](../img/12-intercept-edit-request.png)

6. Press `Ctrl+L` to recalculate `Content-Length` after changing a body size.
7. Press `Ctrl+S` to forward the modified bytes, or press `Esc` to cancel and keep the flow paused.

If you need to inspect an HTTP/2 response body, arm response interception (`r`) because observed-only HTTP/2 responses stream without buffering. To modify headers, use HTTP/1.1 because HTTP/2 editing covers bodies only.

## Inject a WebSocket frame

1. Select an active WebSocket flow in the traffic pane.
2. Press `n` to inject a frame from client to server, or press `N` to inject a frame from server to client.
3. Enter the frame payload and confirm sending.
4. Verify the injected frame appears in the flow detail view.

## Related documentation

- [How to filter interception scope and TLS decryption](filter-scope-and-mitm-policy.md)
- [Protocols, Repeater, and export formats](../reference/protocols-and-exports.md)
- [Keybindings](../reference/keybindings.md)
