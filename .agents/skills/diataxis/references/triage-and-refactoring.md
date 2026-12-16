# Triage, Refactoring, and Worked Split

Diagnose mixed documentation, refactor existing pages incrementally, and split tangled pages across the four Diátaxis quadrants.

## Diagnosing Structural Decay

Boundary failure unfolds in three recognizable stages:

1. **Blur.** The author cannot state in one sentence whether a page serves action or cognition, acquisition or application. Titles sound vague ("Working with Retries", "Authentication Guide").
2. **Bleed.** Foreign material leaks into an otherwise identifiable page. A how-to guide pauses mid-task to explain distributed-systems theory, or a reference page adds editorial recommendations alongside flag tables.
3. **Collapse.** Neighboring quadrants merge partially or completely. The most frequent collapses combine tutorial and how-to guide (onboarding a beginner and unblocking an operator in one file) or reference and explanation (placing lookup facts inside discursive background prose).

Serving two masters in one document satisfies neither reader. Fix decay by separating modes rather than papering over the boundary with transitional prose.

## Paragraph-Level Compass Audit Protocol

Apply this five-step audit to any suspect page before rewriting a line:

1. **List every section and paragraph** in document order.
2. **Tag each block on Axis 1.** Decide whether the block informs **action** (concrete doing) or **cognition** (facts or understanding).
3. **Tag each block on Axis 2.** Decide whether it serves **acquisition** (study) or **application** (work).
4. **Determine the page's primary quadrant** from its title, opening sentence, and dominant user goal.
5. **Mark every mismatched block** with its native quadrant (`Tutorial`, `How-to`, `Reference`, or `Explanation`) as an extraction candidate.

If more than one quadrant makes up a substantial share of the page, schedule a split instead of an in-place edit.

## The Iterative One-Thing Loop

Do not halt releases to reorganize an entire documentation repository upfront. Follow the incremental Diátaxis improvement loop (what `diataxis.fr` calls doing one thing at a time):

1. **Look at what is in front of you.** Open one live page that readers use today.
2. **Ask how it could improve.** Spot one concrete blur, bleed, or collapse defect using the Compass.
3. **Pick one small improvement.** Choose one bounded edit you can finish right now, such as moving a flag table to `docs/reference/` or pulling a rationale section into `docs/explanation/`.
4. **Do that thing.** Move the extracted block, leave a crisp cross-link in its place, and verify links and Vale output before stopping or moving to the next defect.

After extracting each draft into its native folder, invoke the matching specialist skill (`diataxis-tutorial`, `diataxis-how-to`, `diataxis-reference`, or `diataxis-explanation`) to polish structure, tone, and quadrant-specific quality checks.

## Worked Example of Splitting a Mixed `beacon` Document

Consider `beacon`, a fictional command-line tool that runs HTTP health checks. An existing repository contains one tangled page (`docs/getting-started-with-retries.md`) that combines newcomer onboarding, a production configuration recipe, every CLI flag, and back-off theory.

### Mixed-Quadrant Draft (Before)

The fenced markdown block below isolates intentional anti-patterns so prose linters do not flag them:

```markdown
# Getting Started with Beacon Retries

Welcome! In this guide you will learn how to install beacon, run your first
health check, configure production TLS retries, and understand why exponential
back-off matters under the hood.

## First Check and Production Setup

First, let's initialize a workspace by running `beacon init`. This creates
`beacon.yaml`. You can also pass `--format json` or `--strict-tls` if you
prefer custom output.

Now, to configure retries in production when an upstream endpoint flakes out:
1. Open `beacon.yaml` and set `retries.max_attempts: 5`.
2. You should also set `retries.base_delay: 250ms` and `tls.ca_bundle`.
3. Run `beacon check --config beacon.yaml`.

## All CLI Flags

| Flag | Default | Description |
|---|---|---|
| `--config` | `beacon.yaml` | Path to the check manifest |
| `--format` | `text` | Output format (`text` or `json`) |
| `--strict-tls` | `true` | Enforce certificate chain validation |
| `--timeout` | `5s` | Per-attempt HTTP request timeout |

## Why Exponential Back-off Works

The reason beacon doubles wait intervals between failed probes is that fixed
retry loops synchronize client traffic and create thundering herds against
recovering services. Historically, jittered back-off proved safer than linear
polling because it spreads recovery load across time.
```

### Paragraph-Level Compass Diagnosis

| Draft block | Axes | Native quadrant | Defect found | Target file and skill |
|---|---|---|---|---|
| Opening paragraph | Mixed | Collapse | Promises onboarding, production config, flags, and theory together | Split across four pages |
| `beacon init` walkthrough | Action + acquisition | Tutorial | Bleeds optional flags (`--format`, `--strict-tls`) into beginner flow | `docs/tutorial/first-health-check.md` (`diataxis-tutorial`) |
| Production retry steps | Action + application | How-to guide | Merged into tutorial, with weak advice ("You should") | `docs/how-to/configure-retry-backoff.md` (`diataxis-how-to`) |
| `All CLI Flags` table | Cognition + application | Reference | Bleeds exhaustive flag catalog into an action page | `docs/reference/cli-and-config.md` (`diataxis-reference`) |
| `Why Exponential Back-off Works` | Cognition + acquisition | Explanation | Interrupts task flow with conceptual rationale | `docs/explanation/retry-and-tls-design.md` (`diataxis-explanation`) |

### Clean Four-Quadrant Split and Cross-Links (After)

Apply the split incrementally, one extraction at a time, and hand each resulting file to its specialist skill:

1. **`docs/tutorial/first-health-check.md`** (routed to `diataxis-tutorial`).
   - **Scope.** Guided beginner lesson taking a newcomer from `beacon init` to one passing `beacon check` with visible expected output and zero optional flags.
   - **Cross-links.** Links at the end to `docs/how-to/configure-retry-backoff.md` for production tasks and `docs/reference/cli-and-config.md` for available flags.
2. **`docs/how-to/configure-retry-backoff.md`** (routed to `diataxis-how-to`).
   - **Scope.** Direct imperative steps under `# How to configure retry back-off and TLS validation` assuming `beacon` is already installed and working.
   - **Cross-links.** Links to `docs/reference/cli-and-config.md` for every retry and TLS field and `docs/explanation/retry-and-tls-design.md` for back-off trade-offs.
3. **`docs/reference/cli-and-config.md`** (routed to `diataxis-reference`).
   - **Scope.** Neutral, authoritative specification of `beacon check` flags, `beacon.yaml` retry and TLS schema keys, defaults, exit codes, and a minimal syntax example.
   - **Cross-links.** Links to `docs/how-to/configure-retry-backoff.md` for task procedures.
4. **`docs/explanation/retry-and-tls-design.md`** (routed to `diataxis-explanation`).
   - **Scope.** Discursive discussion explaining why `beacon` uses jittered exponential back-off and strict TLS defaults, comparing alternatives and operational trade-offs without numbered step lists.
   - **Cross-links.** Links to `docs/how-to/configure-retry-backoff.md` for configuring settings and `docs/reference/cli-and-config.md` for exact keys.

### Post-Split Verification

After each specialist skill finalizes its target page, delete or redirect the legacy mixed page and run automated validation:

```bash
vale docs/
```

Confirm zero quadrant-style alerts across all four directories and verify that every cross-link resolves to a real target file.
