# Tutorial before-and-after examples and template

These examples demonstrate how to transform broken, mixed-quadrant drafts into Diátaxis-compliant tutorials using the fictional `beacon` CLI HTTP health-check tool.
Every compliant rewrite and the standalone tutorial satisfy all six Vale `Tutorial` rules (`Tutorial.Opening`, `Tutorial.Steps`, `Tutorial.We`, `Tutorial.Expectations`, `Tutorial.Options`, and `Tutorial.Explanation`).

## Example 1: fixing the title and opening promise

### Before (non-compliant)

```markdown
# How to Monitor HTTP Endpoints with beacon

In this tutorial, you will learn all about service observability, HTTP status
codes, and how beacon works under the hood to keep production systems reliable.
You should already be familiar with YAML schemas and CI pipelines.
```

**Problems**

- Uses a `How to ...` title suited for `diataxis-how-to`.
- Promises an abstract mental state (`you will learn`) rather than a concrete artifact.
- Triggers `Tutorial.Explanation` (`under the hood`) and assumes prior practitioner competence.
- Uses distant second-person framing (`You should`) instead of companion voice (`we`).

### After (compliant)

```markdown
# Build your first health check with beacon

In this tutorial, we will create a `beacon.yaml` configuration file, check a
local test endpoint, and inspect the live status report in our terminal.
```

**Why it works**

- States a concrete beginner milestone in `# H1`.
- Opens with `In this tutorial, we will ...`, satisfying `Tutorial.Opening` and `Tutorial.We`.
- Sets a controlled local scope with no assumed production mastery.

---

## Example 2: removing choices, lectures, and silent steps

### Before (non-compliant)

```markdown
## Configure a Check

Create a config file. Alternatively, you can also pass every endpoint as a CLI
flag if you prefer not to maintain YAML. Optionally, set `retries: 3` or
configure custom TLS certificates.

Under the hood, this is because HTTP probes use exponential back-off to prevent
thundering herds in distributed networks. In theory, three retries cover most
transient blips.

Run `beacon check`.
```

**Problems**

- Introduces branching choices (`Alternatively`, `you can also`, `if you prefer`, `Optionally`), violating `Tutorial.Options`.
- Embeds a conceptual lecture (`Under the hood`, `this is because`, `In theory`), violating `Tutorial.Explanation` and breaking the learner's hands-on flow.
- Omits numbered steps (`Tutorial.Steps`), expected terminal output (`Tutorial.Expectations`), and companion voice (`Tutorial.We`).

### After (compliant)

````markdown
## Run our first check

1. Create a starter configuration file in our working directory:

   ```bash
   beacon init
   ```

   You will see a confirmation message:

   ```text
   Created beacon.yaml with 1 sample endpoint.
   ```

   Notice that `beacon init` placed a ready-to-run `beacon.yaml` file in the
   current folder.

2. Run the health check against our configured endpoint:

   ```bash
   beacon check
   ```

   The output shows a green passing summary:

   ```text
   PASS  https://example.com/health  200 OK  (84ms)
   1 passed, 0 failed
   ```

   If the output shows `beacon.yaml: not found`, check that you are in the
   same directory where we ran `beacon init`.
````

**Why it works**

- Follows one linear path using numbered steps (`Tutorial.Steps`) and shared `we`/`our` phrasing (`Tutorial.We`).
- Pairs every command with exact output (`You will see`, `The output shows`), an environmental cue (`Notice that`), and a recovery cue (`Tutorial.Expectations`).
- Contains zero options (`Tutorial.Options`) and zero embedded lectures (`Tutorial.Explanation`).

---

## Complete compliant tutorial (`beacon`)

Save a standalone tutorial like this under `docs/tutorial/first-health-check.md`:

````markdown
# Build your first health check with `beacon`

In this tutorial, we will initialize a `beacon` workspace and run a repeatable
HTTP health check in `beacon.yaml` so we can observe both passing and failing
results in our terminal.

## Prerequisites

We need the following controlled setup before starting:

- `beacon` version 1.4 or later available on our shell `PATH`.
- A terminal open in a workspace directory where `beacon-lab` does not yet exist.

## Step 1: create the starter workspace

Let's move into our lab directory and generate a minimal configuration file.

1. Open a terminal and create the lab directory:

   ```bash
   mkdir beacon-lab
   cd beacon-lab
   ```

2. Generate a starter `beacon.yaml` file:

   ```bash
   beacon init
   ```

   You will see this confirmation:

   ```text
   Created beacon.yaml with 1 sample endpoint.
   ```

   Notice that your directory now contains one `beacon.yaml` file.

   If the output shows `command not found`, check that your shell `PATH`
   includes the `beacon` binary.

## Step 2: run the default check

Now that we have `beacon.yaml`, let's run our first health check.

1. Execute the check command:

   ```bash
   beacon check
   ```

   The output shows the checked URL, HTTP status, and response time:

   ```text
   PASS  https://example.com  200 OK  (76ms)
   1 passed, 0 failed
   ```

   If the output shows `beacon.yaml: not found`, check that your terminal is
   still inside `beacon-lab`.

## Step 3: add a second endpoint and observe a failure

Let's edit `beacon.yaml` so we can see how `beacon` reports a failing check
alongside a passing one. We use HTTPS URLs for encrypted checks.

1. Replace the contents of `beacon.yaml` with the following configuration:

   ```yaml
   endpoints:
     - name: homepage
       url: https://example.com
       expect_status: 200
     - name: missing-page
       url: https://example.com/does-not-exist
       expect_status: 200
   ```

2. Save `beacon.yaml` and run the check command again:

   ```bash
   beacon check
   ```

   You will see one passing line and one failing line:

   ```text
   PASS  homepage      https://example.com                 200 OK         (74ms)
   FAIL  missing-page  https://example.com/does-not-exist  404 Not Found  (81ms)
   1 passed, 1 failed
   ```

   Notice that `beacon` prints the exact HTTP status code that broke our
   expectation (`404 Not Found`).

## Step 4: fix the expectation and repeat the check

Now let's update `expect_status` for `missing-page` and confirm both checks
pass reliably.

1. Change `expect_status: 200` to `expect_status: 404` under `missing-page` in
   `beacon.yaml`.
2. Save the file and run `beacon check` twice in a row:

   ```bash
   beacon check
   beacon check
   ```

   The output shows `2 passed, 0 failed` on both runs:

   ```text
   PASS  homepage      https://example.com                 200 OK         (72ms)
   PASS  missing-page  https://example.com/does-not-exist  404 Not Found  (79ms)
   2 passed, 0 failed
   ```

   If the second endpoint still reports `FAIL`, check that you saved
   `beacon.yaml` after changing `expect_status` to `404`.

## Next steps

We built, verified, and repaired a two-endpoint `beacon` configuration from
scratch. Continue from here:

- Solve production tasks in [Configure custom Transport Layer Security (TLS) verification](../how-to/configure-tls.md).
- Look up every configuration key in the [`beacon.yaml` reference](../reference/beacon-yaml.md).
- Read the design background in [Why `beacon` uses exponential back-off](../explanation/retry-backoff.md).
````

---

## Reusable tutorial skeleton template

Copy this structure when starting a new tutorial under `docs/tutorial/`:

````markdown
# <Concrete beginner milestone or small project>

In this tutorial, we will <build/create concrete artifact>, <run concrete
action>, and <observe concrete result>.

## Prerequisites

We need the following controlled setup before starting:

- <Tool name and exact minimum version>
- <Clean starter directory or fixture>

## Step 1: <first concrete action>

Let's start by <brief concrete setup sentence>.

1. <First direct imperative action>:

   ```bash
   <exact command>
   ```

   You will see:

   ```text
   <exact expected output>
   ```

   Notice that <subtle environmental or UI cue to observe>.

## Step 2: <second concrete action>

Now that we have <result from Step 1>, let's <next concrete action>.

1. <Next direct imperative action>:

   ```bash
   <exact command>
   ```

   The output shows:

   ```text
   <exact expected output>
   ```

   If the output shows `<common error>`, check that <short recovery step>.

## Step 3: <verify and repeat>

1. Run `<command>` again to confirm the result repeats consistently.

   You will see `<expected confirmation>`.

## Next steps

We created `<artifact>` and verified `<outcome>`. Continue from here:

- Follow a task recipe in `<How-to guide link>`.
- Browse all flags and fields in `<Reference page link>`.
- Explore design rationale in `<Explanation page link>`.
````
