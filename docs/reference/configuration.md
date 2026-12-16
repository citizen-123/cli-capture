# Configuration reference

Schema specification for `cli-capture` JSON configuration files, preset resolution, theme keys, glyphs, borders, and keybinding actions.

## File locations and precedence

`cli-capture` reads settings from:

```text
~/.config/cli-capture/config.json
```

When `XDG_CONFIG_HOME` is set, the default path is `$XDG_CONFIG_HOME/cli-capture/config.json`. If the default file does not exist, `cli-capture` falls back to `<dir>/config.json` (default `~/.cli-capture/config.json`) if present, and otherwise uses built-in defaults without creating a file.

Files supplied to `-config` merge left to right on top of the default config file:

- Values containing `/`, a leading `.`, or a `.json` suffix resolve as file paths.
- Bare names (such as `work`) resolve as presets at `~/.config/cli-capture/<name>.json`.
- Merging is per field for theme settings and per context for keybindings.
- A missing default file is valid. A missing `-config` file, malformed JSON, unknown key, unknown color, or unknown action stops startup with an error showing the file path.

## Schema example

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
    "border": "rounded"
  },
  "keys": {
    "leader": "ctrl+b",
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

## Theme fields

### Built-in base themes (`theme.base`)

| Name | Description |
|---|---|
| `dark` | Default 256-color palette for dark terminals. |
| `light` | Darker foregrounds for light terminal backgrounds. |
| `high-contrast` | Maximally separated 16 basic ANSI colors. |
| `none` | No color output; bold, reverse, and borders remain active. |

`-theme` overrides `theme.base`. Setting `NO_COLOR` strips colors regardless of theme while preserving glyphs and borders.

### Color keys (`theme.colors`)

Values accept an ANSI 256 index (`"196"`), a hex triplet (`"#ff8800"`), or `""` (plain styling).

| Key | Target element |
|---|---|
| `focused`, `unfocused` | Active and inactive pane borders. |
| `title` | Pane titles. |
| `pending` | `PAUSED` flow rows. |
| `flag` | Flagged flow rows. |
| `keycap` | Key labels in the help overlay. |
| `dim` | Secondary text. |
| `section` | Section headings. |
| `status2xx`, `status3xx`, `status4xx`, `status5xx` | Status code column by HTTP class. |
| `json.key`, `json.string`, `json.number`, `json.literal`, `json.punct` | JSON syntax tokens in the detail view. |
| `statusbar.mode` | Mode chip (`monitor`, `req:on`). |
| `statusbar.text` | Status bar message beside the mode chip. |

### Glyphs and borders (`theme.glyphs`, `theme.border`)

| Key | Default | Target element |
|---|---|---|
| `glyphs.flag` | `⚑` | Marker on flagged rows (`""` disables the marker). |
| `glyphs.pointer` | `▶` | Pointer on paused flows and editor rows. |
| `glyphs.arrow` | `▸` | Title arrow in detail and Repeater views. |
| `border` | `rounded` | Pane and overlay border style: `rounded`, `normal`, `thick`, `double`, or `hidden`. |

## Keybinding fields

### Leader (`keys.leader`)

Sets the global prefix key. The default is `ctrl+space`, which terminals send as a NUL byte. `ctrl+@` names the same key. Other accepted values are `ctrl+a` through `ctrl+z`, excluding `ctrl+i` (Tab) and `ctrl+m` (Enter). The `-leader` flag overrides this field.

The leader is read before any view handles a key, so it works in editors, prompts, the Repeater, and help. Help and footer hints show the effective leader. Upgrading from a release that used `Ctrl+A`? See [Upgrading from the `Ctrl+A` leader](../../README.md#upgrading-from-the-ctrla-leader).

Startup rejects any binding in another context whose key has the same terminal key code as the leader, including aliases such as `ctrl+@` for `ctrl+space`. This also applies to the default editor and Repeater bindings: to use `ctrl+s`, `ctrl+l`, `ctrl+r`, `ctrl+o`, or `ctrl+q` as the leader, first unbind the conflicting action with `"none"`.

### Contexts and actions (`keys.bindings`)

`keys.bindings` maps `<context> -> <key> -> <action>`. Setting an action to `"none"` unbinds the key. Key names match the help overlay: single characters, `enter`, `esc`, `tab`, `up`, `down`, `ctrl+<key>`, and `" "` for space. Binding an action outside its defined context is rejected at startup.

| Context | Valid actions |
|---|---|
| `leader` | `pane.switch`, `split.shrink`, `split.grow`, `mouse.capture`, `intercept.requests`, `intercept.responses`, `pause.inspect`, `job.cancel`, `session.save`, `export.har`, `export.flagged`, `help.toggle`, `app.quit` |
| `traffic` | `flow.prev`, `flow.next`, `flow.host-next`, `flow.host-prev`, `flow.flag`, `flow.flagged-only`, `flow.sort`, `flow.filter`, `flow.command`, `flow.detail`, `flow.resend`, `repeater.open`, `export.curl`, `paused.edit`, `paused.forward`, `paused.drop`, `ws.inject.client`, `ws.inject.server`, `intercept.requests`, `intercept.responses`, `help.toggle` |
| `detail` | `detail.save`, `detail.toggle-format`, `detail.close` |
| `editor` | `editor.send`, `editor.fix-length`, `editor.replace-body`, `editor.cancel`, `app.quit` |
| `repeater` | `repeater.cycle-focus`, `repeater.cycle-mode`, `repeater.send`, `editor.replace-body`, `repeater.close`, `app.quit` |

## See also

- [How to customize themes, glyphs, and keybindings](../how-to/customize-theme-and-keybindings.md)
- [Keybindings](keybindings.md)
- [CLI flags, environment variables, and files](cli-and-files.md)
