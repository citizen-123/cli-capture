# How to replay and fuzz requests with Repeater

This guide shows you how to resend and edit captured requests in the Repeater. It also covers parameterized payload attacks for finding outlier responses, and how to cancel a running job.

## Resend one request

1. In the traffic pane, select an HTTP/1.1, HTTP/2, or gRPC flow.
2. If you want an exact resend without edits, press `x`. The resend runs as a background job and appends its result to the traffic list as a new flow.
3. To edit before sending, press `R` to open the flow in the Repeater.

   ![Repeater with inline response](../img/09-repeater-inline-response.png)

4. Modify the URL, headers, or body in the request pane. Unchanged sends and header-only edits keep the original body bytes. To replace a body that the editor shows as a placeholder, press `Ctrl+R` and type the new text.
5. Press `Ctrl+S` to send the request. A malformed request line or header reports an error before anything is sent. The response appears inline below the request.
6. Press `Esc` when finished. Closing the Repeater does not cancel a running job.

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

5. Check the planned request count that the Repeater shows before you start. In `cluster-bomb` mode the list lengths multiply, so three lists of ten values plan 1,000 requests.
6. Press `Ctrl+S` to start the attack. Each successful request appears in the traffic list as a flow tagged with its payload values. The traffic list and the terminal pane still respond to input while the job runs.
7. Close the Repeater with `Esc`, then press `o` in the traffic list to sort by status or response size and surface outliers.

   ![Sort by size](../img/08-sort-by-size.png)

8. Flag interesting results with `Space`, then press `Ctrl+Space f` to write them to `flagged.txt`.

## Track or cancel a running job

Resends and Repeater attacks share one job slot. Starting a second job while one runs reports the active job instead of sending overlapping traffic.

1. Watch the job row, which remains on screen after the Repeater closes. It shows planned, attempted, successful, failed, and canceled requests.
2. To stop the job, press `Ctrl+Space c` from any view, or run `:cancel` in the traffic pane. Cancellation stops the request in progress and prevents later attack requests.
3. Confirm that the job row reports the job as canceled rather than complete.

   ![Canceled resend](../img/16-resend-canceled.png)

Quitting `cli-capture` also cancels the running job and waits for it to stop.

## Related documentation

- [Protocols, Repeater, and export formats](../reference/protocols-and-exports.md)
- [How to export captures and reload sessions](export-and-reload-sessions.md)
- [Keybindings](../reference/keybindings.md)
