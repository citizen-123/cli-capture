# How to customize themes, glyphs, and keybindings

This guide shows you how to customize themes and keybindings in `cli-capture`. It also covers layering config presets per run.

## Create a default configuration file

1. Create `~/.config/cli-capture/config.json` (or `$XDG_CONFIG_HOME/cli-capture/config.json` if `XDG_CONFIG_HOME` is set).
2. Add only the keys you want to override:

   ```json
   {
     "theme": {
       "base": "dark",
       "colors": {
         "focused": "#ff8800",
         "status5xx": "196"
       },
       "glyphs": {
         "flag": "*",
         "pointer": ">",
         "arrow": "-"
       },
       "border": "normal"
     },
     "keys": {
       "leader": "ctrl+g",
       "bindings": {
         "traffic": {
           "p": "flow.prev",
           "n": "flow.next",
           "x": "none"
         }
       }
     }
   }
   ```

3. Start `cli-capture` and press your leader followed by `?` (`Ctrl+G ?` in this example) to verify the help overlay reflects your updated leader key and bindings. Any invalid key, color, or action stops startup with an error specifying the file.

## Change the leader key

The default leader is `Ctrl+Space`. If your terminal or multiplexer captures `Ctrl+Space`, or you prefer the old `Ctrl+A` leader, move the leader without changing other bindings.

1. Pass `-leader ctrl+g` (or `-leader ctrl+a` for the old leader) on the command line for one run, or set `keys.leader` in `config.json` to keep the change. The flag overrides the file.
2. Press the new leader followed by `?` and confirm that the help overlay and footer hints show the new key.
3. If startup reports that a key conflicts with the leader, unbind that action in its context with `"none"`, or choose another leader.

## Layer presets per run

1. Save additional JSON files next to `config.json` (such as `~/.config/cli-capture/work.json` and `~/.config/cli-capture/light.json`).
2. Pass preset names or explicit file paths with `-config` (repeatable or comma-separated):

   ```bash
   cli-capture -config work,light -- gh pr list
   cli-capture -config ./ci.json -- some-cli
   ```

   Files merge left to right on top of `config.json` per field and per keybinding context. To override only the base theme for one run, pass `-theme light`.

3. Inspect `~/.cli-capture/cli-capture.log` to confirm which files merged and which theme and leader resolved:

   ```text
   config: /home/you/.config/cli-capture/config.json + /home/you/.config/cli-capture/work.json
   theme: light
   keys: leader ctrl+b
   ```

## Related documentation

- [Configuration reference](../reference/configuration.md)
- [Keybindings](../reference/keybindings.md)
- [CLI flags, environment variables, and files](../reference/cli-and-files.md)
