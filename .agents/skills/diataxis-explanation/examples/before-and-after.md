# Explanation Before-and-After Rewrites and Skeleton

These examples show how to repair the three most common explanation anti-patterns using the fictional `beacon` HTTP health-check CLI tool. Each non-compliant draft sits inside a fenced block. Each compliant rewrite obeys Diátaxis boundaries and Vale `Explanation` lint rules.

## 1. Procedural creep (how-to steps inside explanation)

### Before (non-compliant)

```markdown
# Health checks in beacon

`beacon` checks your endpoints over HTTP. To check a service, follow these steps:

1. Run `beacon init` to create a `beacon.yaml` file.
2. Open `beacon.yaml` in your editor and set `interval: 10s`.
3. Configure `timeout: 2s` for slow endpoints.
4. Run `beacon check` to verify the service responds with HTTP 200.
```

**Problems with this draft.** It opens with a command recipe instead of answering "why." It triggers `Explanation.Instruction` on imperative list items (`Run`, `Open`, `Configure`) and triggers `Explanation.Why` because no causal rationale appears.

### After (compliant)

#### About health-check separation in `beacon`

Why does `beacon` distinguish lightweight liveness checks from deeper readiness checks instead of relying on one HTTP 200 probe? This section explores the operational difference between a running process and a service ready to accept traffic.

Historically, teams built one `/health` endpoint that queried every downstream database and queue. When one database slowed down, every app instance failed its health check together and orchestrators restarted working processes in a loop. Separating liveness from readiness prevents that cascade because process restarts only happen when the process itself stalls, while load balancers stop routing traffic when a downstream dependency degrades.

The trade-off is maintaining two probe endpoints with distinct contracts. That small extra surface prevents cascading restarts during partial outages. For setup steps, see [How to configure liveness and readiness checks](../how-to/configure-health-checks.md).

## 2. Reference bleed (lookup table inside explanation)

### Before (non-compliant)

```markdown
# Understanding beacon.yaml

`beacon.yaml` controls probe behavior with the following options:

| Option | Type | Default | Description |
|---|---|---|---|
| `target` | string | none | Endpoint URL to probe |
| `interval` | duration | `30s` | Time between checks |
| `timeout` | duration | `5s` | Per-request timeout |
| `retries` | int | `3` | Retry attempts on failure |

(Followed by 12 more rows covering every backoff and TLS flag.)
```

**Problems with this draft.** It dumps an exhaustive option catalog into conceptual prose (violating `Explanation.Reference` once the full table exceeds 6 lines) and omits all "why" context (violating `Explanation.Why`). Lookup readers end up searching inside `docs/explanation/` instead of `docs/reference/`.

### After (compliant)

#### About declarative configuration in `beacon`

Why does `beacon` read probe definitions from a versioned `beacon.yaml` file instead of relying solely on command-line flags? A declarative file keeps monitoring policy beside service source code so that teams review timeout and retry changes through the same pull-request process as app code.

Command-line flags remain useful for ad-hoc checks during an incident, because operators need fast overrides without editing checked-in files. For ongoing fleet checks, flag lists grow brittle and drift across servers. Centralizing defaults in `beacon.yaml` gives every environment a shared baseline while leaving flags available for one-off diagnostics. For the complete list of fields, types, and defaults, see the [`beacon.yaml` schema reference](../reference/beacon-yaml.md).

## 3. False neutrality and missing "why"

### Before (non-compliant)

```markdown
# TLS verification in beacon

`beacon` validates server TLS certificates using the operating system trust store.
Certificates with mismatched hostnames or expired dates fail verification.
Custom certificate authorities are supported through the `ca_bundle` field.
```

**Problems with this draft.** It reads like dry reference prose. It states what `beacon` does without explaining *why* strict verification is the default, what risk it mitigates, or how to weigh alternative setups (violating `Explanation.Why`).

### After (compliant)

#### About strict TLS verification in `beacon`

The reason `beacon` enforces full TLS hostname and chain verification by default is to catch broken certificates before customers hit them. A health checker that ignores certificate errors creates a dangerous monitoring gap, because an expired certificate looks identical to a valid endpoint until real browsers refuse the connection.

Some teams prefer disabling TLS checks in staging clusters that rely on self-signed certificates. That shortcut looks convenient at first, but it hides trust-chain regressions until deployment day. A stronger approach uses a private certificate authority via `beacon`'s custom bundle support so that staging exercises the same verification path as production. For configuration steps, see [How to trust a custom certificate authority](../how-to/custom-ca.md).

## Reusable explanation skeleton template

Use this template when drafting a new page under `docs/explanation/`. It satisfies every Diátaxis principle and passes `Explanation.Why`, `Explanation.Instruction`, and `Explanation.Reference`:

```markdown
# About <concept or architectural topic>

Why does <system> <make design choice A> instead of <alternative B>? This topic explores <declared scope boundary>, leaving step-by-step procedures and complete option listings to sibling guides.

## Context and background

Historically, <prior approach or industry constraint>. That model breaks down when <concrete pressure>, because <underlying cause>.

An <element in this system> is analogous to <familiar concept in another domain>. However, <key distinction that shapes this design>.

## How the parts interact

When <triggering condition occurs>, <component X> interacts with <component Y> as follows:

- **<Stage or property one>.** <Conceptual consequence and why it happens>.
- **<Stage or property two>.** <Conceptual consequence so that outcome holds>.

Because of this interaction, <emergent system behavior>.

## Trade-offs and alternatives

Some teams prefer <alternative approach> because <valid strength>. That approach fits <narrow context>, but <limiting constraint>.

The trade-off with <system's chosen design> is <honest cost>, because <technical reason>. Choosing this behavior avoids <larger operational failure>.

## Related documentation

- For step-by-step instructions on <task>, see [How to <perform task>](../how-to/<task-guide>.md).
- For complete flag, schema, or API details, see the [<component> reference](../reference/<component>.md).
- For a guided first walkthrough, see the [<product> getting-started tutorial](../tutorial/<lesson>.md).
```
