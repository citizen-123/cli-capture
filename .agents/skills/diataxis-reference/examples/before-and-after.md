# Diátaxis Reference: Before-and-After Examples and Template

All examples below use `beacon`, a command-line tool for HTTP health checks configured via `beacon.yaml`. Non-compliant ("Before") drafts appear inside fenced `markdown` blocks so anti-pattern phrasing remains isolated from live prose.

## Example 1: Removing Instruction, Opinion, and Narration from a CLI Reference

### Before (Non-Compliant)

```markdown
# Using beacon check

In this section we will look at the powerful `beacon check` command. Let's walk
through the flags you should know!

It is a good idea to pass `--timeout 5s` so slow servers do not hang your CI
pipeline. We recommend setting `--retries 3` as a best practice. Unfortunately,
TLS verification is enabled by default, so if you have a self-signed certificate
it is easy to simply pass `--insecure`. Now we will look at exit codes: as we
saw earlier, zero means success.
```

### Why It Fails

- **Title uses an action gerund (`Using beacon check`).** Reference titles specify the machinery (`beacon check`), not a user activity.
- **Walkthrough narration (`Reference.Walkthrough`).** `In this section we`, `Let's`, `Now we`, and `as we saw` narrate a guided tour instead of listing facts.
- **Advice and recommendations (`Reference.Instruction`).** `you should`, `It is a good idea`, `We recommend`, and `best practice` instruct the reader instead of stating behavior.
- **Subjective opinions (`Reference.Opinion`).** `powerful`, `Unfortunately`, `it is easy to`, and `simply` inject editorial judgment.
- **Missing code example and incomplete structure (`Reference.Examples`).** Flags, types, defaults, and exit codes appear inside conversational prose with no syntax block.

### After (Compliant)

#### `beacon check`

Executes HTTP health checks against every target defined in `beacon.yaml` and prints the result summary to standard output.

**Synopsis**

```sh
beacon check [flags] [target ...]
```

**Flags**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--config`, `-c` | `string` | `beacon.yaml` | Path to the configuration file. |
| `--timeout` | `duration` | `10s` | Per-request timeout. Values below `1s` fail validation. |
| `--retries` | `int` | `0` | Number of retry attempts after a failed probe. |
| `--insecure` | `bool` | `false` | Disables verification of TLS certificates. |

**Exit Codes**

| Code | Meaning |
|---|---|
| `0` | All targets returned an expected HTTP status within timeout. |
| `1` | One or more targets failed after all retry attempts. |
| `2` | Configuration or flag validation failed. |

**Constraints**

`--insecure` disables X.509 chain and hostname verification and must not be used on untrusted networks.

**Example**

```sh
beacon check --config prod-beacon.yaml --timeout 5s --retries 3 api-gateway
```

## Example 2: Separating Reference Specs from Conceptual Explanation

### Before (Non-Compliant)

```markdown
# Retry Configuration in beacon.yaml

Retries exist because transient network partitions and load-balancer restarts
happen constantly in distributed systems. The reason `beacon` uses exponential
back-off with jitter is to prevent synchronized clients from creating a
thundering herd that overwhelms a recovering origin server.

Configure `retry.max_attempts` (default 0) and `retry.base_delay` (default
`250ms`) under each target. When designing resilient checks, consider how long
your upstream circuit breaker stays open before choosing a delay.
```

### Why It Fails

- **Cognition-axis collapse.** The first and third paragraphs explain *why* exponential back-off exists and offer design advice, which belong in `docs/explanation/` and `docs/how-to/`.
- **Buried specifications.** Key types, units, valid ranges, and defaults appear inline inside a prose sentence instead of a scannable schema table.
- **Missing code example (`Reference.Examples`).** No valid YAML snippet shows where the `retry` keys sit inside `beacon.yaml`.

### After (Compliant)

#### `retry` Object (`beacon.yaml`)

Configures per-target retry behavior for failed HTTP probes inside a `targets` entry in `beacon.yaml`.

**Fields**

| Field | Type | Default | Constraints | Description |
|---|---|---|---|---|
| `max_attempts` | `int` | `0` | `0` to `10` | Maximum retry attempts after the initial request fails. |
| `base_delay` | `duration` | `250ms` | `50ms` to `30s` | Initial wait interval before the first retry. |
| `max_delay` | `duration` | `5s` | `>= base_delay` | Upper cap on computed exponential back-off delay. |
| `jitter` | `bool` | `true` | `true` or `false` | Applies randomized full jitter to each back-off interval. |

**Example**

```yaml
targets:
  - name: api-gateway
    url: https://api.example.com/healthz
    retry:
      max_attempts: 3
      base_delay: 250ms
      max_delay: 4s
      jitter: true
```

**See Also**

- For the design rationale behind exponential back-off and jitter, see `docs/explanation/retry-backoff-design.md`.
- For tuning retry budgets in CI pipelines, see `docs/how-to/configure-ci-health-checks.md`.

## Complete Standalone Golden Reference Page

The document below represents a full, standalone page under `docs/reference/cli-check.md` that passes every Diátaxis Reference rule and every Vale `Reference` check.

````markdown
# `beacon check`

Runs HTTP health checks against targets declared in `beacon.yaml` or passed as
positional target names.

## Synopsis

```sh
beacon check [flags] [target ...]
```

When the caller omits `target` arguments, `beacon check` probes every entry
under `targets` in the loaded configuration file.

## Flags

| Flag | Type | Default | Description |
|---|---|---|---|
| `--config`, `-c` | `string` | `beacon.yaml` | Path to the YAML configuration file. |
| `--format` | `string` | `text` | Output format (`text` or `json`). |
| `--timeout` | `duration` | `10s` | Maximum duration for one HTTP attempt. |
| `--retries` | `int` | `0` | Retry count overriding `retry.max_attempts` for all targets. |
| `--ca-cert` | `string` | `""` | Path to a PEM-encoded root certificate bundle. |
| `--insecure` | `bool` | `false` | Disables verification of TLS certificates and hostnames. |

## Environment Variables

| Variable | Equivalent Flag | Precedence |
|---|---|---|
| `BEACON_CONFIG` | `--config` | Overridden by `--config`. |
| `BEACON_FORMAT` | `--format` | Overridden by `--format`. |
| `BEACON_CA_CERT` | `--ca-cert` | Overridden by `--ca-cert`. |

## Exit Codes

| Code | Condition |
|---|---|
| `0` | All probed targets returned a status code in `expected_status`. |
| `1` | One or more targets failed due to status mismatch, TLS error, or timeout. |
| `2` | Invalid CLI flag, unreadable file, or schema validation error. |

## Constraints

- Target URLs must specify the `http` or `https` scheme.
- `--timeout` must be at least `1s` and at most `5m`.
- `--ca-cert` and `--insecure` are mutually exclusive. Passing both exits with code `2`.

## Examples

Check every target in the default `beacon.yaml` with JSON output:

```sh
beacon check --format json
```

Check one named target using a custom CA bundle:

```sh
beacon check --config /etc/beacon/prod.yaml --ca-cert /etc/ssl/corp-ca.pem \
  billing-api
```

## See Also

- `docs/reference/configuration-schema.md` for all `beacon.yaml` fields.
- `docs/how-to/configure-ci-health-checks.md` for running checks in CI jobs.
- `docs/explanation/tls-verification.md` for certificate validation behavior.
````

## Reusable Reference Page Skeleton Template

Copy this skeleton when creating a new page under `docs/reference/`. Mirror the exact component hierarchy and remove any section that does not apply to the machinery.

````markdown
# <Exact Component, Command, Module, or Schema Name>

<One to two neutral sentences stating what this component is and what input it
accepts or output it produces.>

## Synopsis

```<language>
<exact command signature, function signature, or endpoint path>
```

## Parameters

| Name | Type | Default | Constraints | Description |
|---|---|---|---|---|
| `<param>` | `<type>` | `<default>` | `<range or rule>` | <Factual behavior.> |

## Return Values

| Value or Code | Condition |
|---|---|
| `<value>` | <Exact condition producing this result.> |

## Constraints

- <Strict operational rule using direct declarative language (`must` or `must not`).>
- <Mutually exclusive options, limits, or side effects.>

## Examples

<One-line factual caption describing the snippet:>

```<language>
<minimal, valid, runnable invocation or configuration>
```

## See Also

- `<docs/reference/...>` for related specifications.
- `<docs/how-to/...>` for step-by-step task guides.
- `<docs/explanation/...>` for architectural rationale.
````
