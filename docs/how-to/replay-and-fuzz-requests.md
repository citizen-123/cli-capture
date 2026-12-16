# How to replay and fuzz requests with Repeater

This guide shows you how to resend and edit captured requests in the Repeater. It also covers parameterized payload attacks for finding outlier responses.

## Resend one request

1. In the traffic pane, select an HTTP/1.1, HTTP/2, or gRPC flow.
2. If you want an exact resend without edits, press `x` to send the flow to its origin and append the new result to the traffic list.
3. To edit before sending, press `R` to open the flow in the Repeater.

   ![Repeater with inline response](../img/09-repeater-inline-response.png)

4. Modify the URL, headers, or body in the request pane.
5. Press `Ctrl+S` to send the request and inspect the response rendered inline below. Press `Esc` when finished.

## Run a multi-payload attack

1. Open a repeatable flow in the Repeater with `R`.
2. Replace target values in the URL, headers, or body with `{{name}}` placeholders (such as `{{user}}` and `{{role}}`).
3. Press `Tab` to move focus to the payloads pane and define one comma-separated list per line:

   ```text
   user = ada, grace, alan
   role = admin, guest
   ```

4. Press `Ctrl+O` to select an attack mode (`single`, `sniper`, `battering-ram`, `pitchfork`, or `cluster-bomb`).

   ![Repeater attack modes](../img/10-repeater-attack-modes.png)

5. Check the total request count before starting, especially in `cluster-bomb` mode where list lengths multiply.
6. Press `Ctrl+S` to launch the attack. Results stream into the traffic list tagged with their payload values without blocking the UI.
7. Close the Repeater with `Esc`, then press `o` in the traffic list to sort by status or response size and surface outliers.

   ![Sort by size](../img/08-sort-by-size.png)

8. Flag interesting results with `Space`, then press `Ctrl+A f` to write them to `flagged.txt`.

## Related documentation

- [Protocols, Repeater, and export formats](../reference/protocols-and-exports.md)
- [How to export captures and reload sessions](export-and-reload-sessions.md)
- [Keybindings](../reference/keybindings.md)
