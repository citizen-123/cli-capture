# Scope specification grammar

Syntax and evaluation rules for `-scope`, `-exclude`, `-mitm`, and `-no-mitm`.

## Role of scope flags

| Question | Flags | Effect on recording |
|---|---|---|
| Pause flow when interception is armed? | `-scope`, `-exclude` | None. Proxied flows are still recorded. |
| Decrypt TLS host with local CA? | `-mitm`, `-no-mitm` | None. Excluded hosts are logged as blind tunnels. |

## Spec syntax

Each flag accepts a comma-separated list of specs:

```text
[!][field:]pattern
```

### Components

| Component | Allowed values |
|---|---|
| `!` | Negates the condition result. |
| `field:` | `host` (default), `path`, `method`, `proto` (or `protocol`), `body`, `any`. |
| `pattern` | `~<regex>` (RE2), `=<exact>`, glob (when containing `*` or `?`), or substring (otherwise). |

- `any` concatenates host, method, path, protocol, and body into one searchable string.
- Glob patterns anchor to the full field value, and `*` matches across `/`.
- Regular expressions use Go RE2 syntax and are unanchored unless written with `^` and `$`.
- Host comparisons fold ASCII case for substring, exact, and glob strategies. Regex patterns remain case-sensitive unless `(?i)` is specified.

### Syntax examples

```text
*.github.com          # host glob
path:/v1/*            # path glob spanning slashes
method:=POST          # exact method match
host:~^(api|cdn)\.    # RE2 host regex
!body:password        # body does not contain "password"
```

## Evaluation postures

| Flags provided | Posture | Default verdict |
|---|---|---|
| Neither flag | Intercept or decrypt all | Include |
| Include flag only (`-scope` or `-mitm`) | Allowlist | Exclude |
| Exclude flag only (`-exclude` or `-no-mitm`) | Denylist | Include |
| Both flags | Excludes evaluated before includes | Exclude |

## Evaluation order and constraints

- Evaluation is first-match-wins. Excludes are evaluated first and take precedence over an overlapping include.
- In glob patterns, `*` and `?` also match newlines, so `body:*password*` matches a multi-line body.
- Multiple comma-separated specs within one flag combine with logical OR (each spec forms one single-condition rule).
- Repeating `-scope`, `-exclude`, `-mitm`, or `-no-mitm` on the command line keeps only the last occurrence.
- Effective policies are written to `~/.cli-capture/cli-capture.log` at startup under `intercept scope:` and `mitm policy:`.

## See also

- [How to filter interception scope and TLS decryption](../how-to/filter-scope-and-mitm-policy.md)
- [CLI flags, environment variables, and files](cli-and-files.md)
- [About the cli-capture architecture](../explanation/architecture.md)
