# Diátaxis How-to Guide: Before-and-After Examples and Template

All examples below use `beacon`, a fictional HTTP health-check CLI (`beacon init`, `beacon check`, and `beacon.yaml`). Every pattern works across any software documentation repository.

## Example 1: Tutorial Bleed and Soft Imperatives

### Before (Non-Compliant)

````markdown
# TLS verification

In this guide, you will learn how to enable custom CA certificates in beacon.
Don't worry if you are new to TLS; this section is for beginners too. Under
the hood, TLS relies on a chain of trust, and this is because browsers and
CLI tools validate leaf certificates against trusted root authorities.

1. You should open your `beacon.yaml` file in a text editor.
2. It is recommended to add the `tls.ca_file` field pointing to your PEM bundle.
3. You can run `beacon check` to test the connection.
````

### What Broke

- **`HowTo.Title`.** `# TLS verification` is a vague noun phrase instead of a concrete goal.
- **`HowTo.Teaching`.** Uses `you will learn`, `Don't worry if`, and `for beginners`.
- **`HowTo.Explanation`.** Inserts `Under the hood` and `this is because` conceptual digressions.
- **`HowTo.Imperative`.** Softens each step with `You should`, `It is recommended to`, and `You can`.

### After (Compliant)

````markdown
# How to trust a custom CA certificate in beacon

This guide shows you how to configure `beacon` to verify HTTPS endpoints signed
by an internal certificate authority (CA).

## Prerequisites

- An existing `beacon.yaml` configuration file
- The PEM-encoded root or intermediate CA bundle on disk

## Steps

1. Open `beacon.yaml` and add the `tls.ca_file` path under the target endpoint:

   ```yaml
   endpoints:
     - name: internal-api
       url: https://api.internal.example/health
       tls:
         ca_file: /etc/ssl/certs/internal-ca.pem
   ```

2. Run the health check against the endpoint:

   ```bash
   beacon check --endpoint internal-api
   ```

3. Verify the command exits with status `0` and reports `TLS: verified`.

Refer to the [`beacon.yaml` reference](../reference/beacon-yaml.md) for all TLS
fields and [TLS trust model](../explanation/tls-trust-model.md) for certificate
validation background.
````

## Example 2: Reference Bloat and Missing Step Sequence

### Before (Non-Compliant)

````markdown
# Retry options for beacon check

Historically, `beacon check` accepted only a timeout flag, and the design of
the retry system evolved to support flaky upstream networks. Below is every
retry option available in `beacon.yaml`:

| Field | Type | Default | Description |
|---|---|---|---|
| `retries.max_attempts` | int | `0` | Maximum retry attempts |
| `retries.initial_delay` | duration | `250ms` | Delay before first retry |
| `retries.max_delay` | duration | `5s` | Upper bound for delay |
| `retries.multiplier` | float | `2.0` | Exponential growth factor |
| `retries.jitter` | bool | `true` | Randomize retry timing |
| `retries.retry_on` | list | `[502, 503]` | HTTP statuses to retry |
| `retries.respect_retry_after` | bool | `true` | Honor Retry-After header |

Set the fields above in `beacon.yaml` and invoke `beacon check`.
````

### What Broke

- **`HowTo.Title`.** `Retry options for beacon check` is a vague noun phrase instead of a concrete user goal.
- **`HowTo.Opening`.** Opens with historical context (`Historically`, `the design of`) instead of stating what the guide shows.
- **`HowTo.Reference`.** Embeds a 9-row Markdown table duplicating reference documentation.
- **`HowTo.Steps`.** Lacks a numbered sequence of direct steps.
- **`HowTo.Explanation`.** Includes `Historically` and `the design of`.

### After (Compliant Standalone Golden Guide)

The standalone guide below satisfies every Diátaxis principle and does not trigger any `HowTo` Vale alerts:

````markdown
# How to configure retry back-off for beacon checks

This guide shows you how to configure exponential retry back-off in `beacon` so
transient HTTP failures retry without overloading recovering endpoints.

## Prerequisites

- `beacon` installed and available on your `PATH`
- A working `beacon.yaml` file with at least one HTTP endpoint

## Configure exponential back-off

1. Open `beacon.yaml` and add a `retries` block to the target endpoint:

   ```yaml
   endpoints:
     - name: checkout-api
       url: https://checkout.example/health
       retries:
         max_attempts: 4
         initial_delay: 250ms
         max_delay: 4s
         multiplier: 2.0
         jitter: true
   ```

2. If you want `beacon` to retry only gateway outages, restrict the status list
   under the same `retries` block:

   ```yaml
   retries:
     retry_on: [502, 503, 504]
   ```

3. Validate the configuration syntax before running checks:

   ```bash
   beacon check --validate-config
   ```

4. Run a verbose check to confirm the retry schedule is active:

   ```bash
   beacon check --endpoint checkout-api --verbose
   ```

5. Confirm the output lists `retries=4`, `initial_delay=250ms`, and
   `max_delay=4s` in the endpoint summary.

## Apply a global default across all endpoints

To reuse the same back-off policy across every endpoint instead of repeating
per-endpoint settings, move the `retries` block under `defaults`:

1. Edit `beacon.yaml` and place `retries` under top-level `defaults`:

   ```yaml
   defaults:
     retries:
       max_attempts: 4
       initial_delay: 250ms
       max_delay: 4s
       multiplier: 2.0
       jitter: true
   ```

2. Run `beacon check --validate-config` to verify inheritance across all
   endpoints.

## Related documentation

- Refer to the [`beacon.yaml` reference](../reference/beacon-yaml.md) for a full
  list of retry fields and defaults.
- Read [Retry strategies and back-off trade-offs](../explanation/retry-strategies.md)
  for background on jitter and retry budgets.
````

## Reusable How-to Guide Skeleton Template

Copy this skeleton when starting a new guide under `docs/how-to/`:

````markdown
# How to configure [feature] for [concrete goal]

This guide shows you how to configure [feature] to [achieve concrete outcome].

## Prerequisites

- [Required tool, credential, or starting state]
- [Existing configuration or access prerequisite]

## Steps

1. Run [first imperative command or edit]:

   ```bash
   [concrete command or config snippet]
   ```

2. Apply [second imperative step].

3. If you want [optional condition], run [branch command].

4. Run `[verification command]` and confirm `[observable success signal]`.

## Related documentation

- Refer to the [[feature] reference](../reference/[feature].md) for a full list
  of options.
- Read [[concept]](../explanation/[concept].md) for design context and
  trade-offs.
````
