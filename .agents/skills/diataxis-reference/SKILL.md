---
name: diataxis-reference
description: Authors and reviews Diátaxis reference documentation, covering neutral technical descriptions of machinery, APIs, CLI flags, configuration schemas, and error catalogs consulted at work. Use when writing or auditing factual product specifications, command tables, or lookup pages rather than step-by-step guides or conceptual essays.
metadata:
  category: documentation
  spec: https://diataxis.fr/reference/
---

# Diátaxis Reference

Reference documentation provides technical descriptions of the machinery and how to operate it. On the Diátaxis map, reference occupies **Cognition** (theoretical knowledge) and **Application (work)**, delivering information-oriented, product-led facts that answer "What are the exact specifications of this component?" Like a map or a food nutrition label, practitioners consult reference for truth and certainty while working rather than reading it cover to cover.

## When to Use This Skill

Apply this skill when the user requests factual lookup documentation for an existing component:

- Public APIs, HTTP endpoints, classes, methods, functions, modules, and type definitions.
- Command-line interfaces, sub-commands, flags, positional arguments, environment variables, and exit codes.
- Configuration file schemas, data formats, default values, operational limits, and error catalogs.
- Audits of existing reference pages that drifted into task recipes, subjective opinions, or conceptual essays.

**Compass decision formula.** Content informs **cognition** (propositional facts) and serves **application** (a practitioner at work) -> **Reference**.

Confirm both axes before drafting:

- **Consulted at work for exact facts.** Stay in `diataxis-reference`.
- **Guided step-by-step tasks or conceptual rationale.** Route immediately using the boundary table below.

## Authoring Rules

1. **Describe and only describe.** State neutral, verifiable facts about the machinery. Keep task procedures, beginner lessons, opinions, speculation, and rationale out of reference pages.

2. **Mirror the machinery.** Align headings, pages, and directory trees 1:1 with the product architecture (packages, modules, classes, endpoints, or sub-commands) so undocumented gaps stand out right away.

3. **Apply uniform patterns.** Repeat one template for signatures, parameters, defaults, return values, and errors across sibling entries so readers scan without stylistic surprises.

4. **Keep facts accurate and complete.** Match every flag, default, limit, and error code to live behavior. Stale or ambiguous specs break the firm platform practitioners rely on at work.

5. **Show concise examples.** Include at least one short fenced code block per page showing valid syntax, payloads, or configuration without turning the snippet into a walkthrough.

6. **State hard constraints directly.** Document strict rules, limits, and safety warnings in plain declarative language (using `must` or `must not`), not soft advice.

7. **Supplement generated output.** Generate specs from source code, docstrings, or schemas where reliable, then add hand-authored constraints and examples. Generated API docs cover only one quadrant and leave tutorials, how-to guides, and explanation unwritten.

## Document Structure

Use one consistent structural layout across every reference page:

| Element | Convention | Example |
|---|---|---|
| Title (`# H1`) | Match the exact component, command, module, endpoint, or schema. Omit action prefixes like `How to` or `Using`. | ``# `beacon check` `` |
| Opening paragraph | State in one or two neutral sentences what the component is and what it accepts or returns. | `Runs HTTP health checks against targets declared in beacon.yaml.` |
| Specification format | Present flags, fields, defaults, limits, and exit codes in tables or lists rather than prose paragraphs. | Markdown tables with `Type` and `Default` columns |
| Cross-links | Point outward to task guides or conceptual background instead of inlining them. | `See docs/how-to/` or `See docs/explanation/` |
| Folder path | Store pages under `docs/reference/` and nest subdirectories matching the codebase tree once flat lists outgrow fast lookup. | `docs/reference/cli-check.md` |

### Repeatable Page Outline

Mirror the machinery using a uniform heading sequence across sibling pages (omit subsections that do not apply to the component):

```markdown
# <Exact Component, Command, Module, or Schema>

<One to two neutral sentences defining the component.>

## Synopsis

## Flags / Parameters / Fields

## Environment Variables

## Return Values / Exit Codes

## Constraints

## Examples

## See Also
```

Keep sibling pages identical in heading order, column names, and type notation. When a component tree grows, mirror package or sub-command nesting inside `docs/reference/` rather than grouping entries by user workflow.

## Language and Style

Write austere, dry, objective, declarative prose. Unconcerned with what the reader is building, reference states what exists.

### Use

- **Factual behavior.** "`beacon check` exits with status `0` when every configured endpoint returns HTTP `200`."
- **Complete enumerations.** "Sub-commands are `init`, `check`, and `validate`."
- **Strict rules and warnings.** "Target URLs must include an `http` or `https` scheme. `timeout` must not be set below `1s`."
- **Minimal code examples.** One or more fenced code blocks showing exact syntax or configuration.

### Avoid and Vale Rules

| Rule | Level | Disallowed or required pattern |
|---|---|---|
| `Reference.Examples` | Suggestion | Require at least one fenced or indented code block per page. |
| `Reference.Instruction` | Error | Ban `you should`, `we recommend`, `it is recommended`, `best practice`, `it is a good idea`. |
| `Reference.Opinion` | Warning | Ban `unfortunately`, `simply`, `easily`, `it is easy to`, `obviously`, `of course`, `powerful`, `convenient`. |
| `Reference.Walkthrough` | Warning | Ban `in this section we`, `let's`, `now we`, `as we saw`, `next you will`. |

Move history, architecture trade-offs, and "why" discussions to `diataxis-explanation`.

## Boundary Checks and Routing

Validate quadrant fit before drafting. If a request belongs solely to another quadrant, stop and hand off to the matching skill instead of writing off-quadrant prose.

| User intent or content signal | Target skill | Boundary cue |
|---|---|---|
| Architecture rationale, design trade-offs, or "why" context | `diataxis-explanation` | Cognition and Study. "Reading in the bath" vs. "boring and unmemorable" specs. |
| Step-by-step recipe solving a real-world goal at work | `diataxis-how-to` | Action and Work. User-led tasks vs. product-led facts. |
| Guided hands-on lesson helping a beginner build skills from scratch | `diataxis-tutorial` | Action and Study. Opposite quadrant on both axes. |
| Mixed page blending specs with recipes or essays, or site hierarchy work | `diataxis` | Classify and split mixed content before authoring individual pages. |

Guard the two neighboring borders with the highest risk of structural collapse:

- **Reference vs. Explanation (Cognition pair).** Keep "boring and unmemorable" lists, tables, and signatures in `diataxis-reference`. Route wide-angle "reading in the bath" discussions to `diataxis-explanation`.
- **Reference vs. How-to (Work pair).** Keep exhaustive option catalogs in `diataxis-reference` and link to them from `diataxis-how-to` so task guides remain short and reference omits procedures.

## Quality Checklist

Verify every item before publishing a reference page:

- [ ] Page structure mirrors the machinery 1:1 and documents every public flag, field, default, return value, and error accurately.
- [ ] Headings, parameter tables, and notation match sibling pages in `docs/reference/`.
- [ ] Opening paragraph defines the component neutrally, with no learning promise or task goal.
- [ ] At least one fenced code block demonstrates concrete syntax or configuration (`Reference.Examples`).
- [ ] Prose contains zero advice phrases (`Reference.Instruction`), opinion words (`Reference.Opinion`), or walkthrough narration (`Reference.Walkthrough`).
- [ ] Task procedures and conceptual "why" material live behind outbound links to `docs/how-to/` and `docs/explanation/`.

### Automated Verification

When a repository configures Vale with the Diátaxis `Reference` style, run Vale on the target page and resolve every alert before merging:

```sh
vale docs/reference/<page>.md
```

Check that the linter passes with zero errors, warnings, or suggestions across `Reference.Examples`, `Reference.Instruction`, `Reference.Opinion`, and `Reference.Walkthrough`. When Vale is not installed, review the page manually against the checklist above.

## References and Examples

- [Official Principles and Boundaries](./references/official-principles.md): read when resolving Reference vs. Explanation or Reference vs. How-to boundaries, reviewing official analogies, or auditing anti-patterns and automation limits.
- [Before-and-After Rewrites and Reference Template](./examples/before-and-after.md): read when refactoring polluted reference pages, or when copying a Vale-clean `beacon` example or compliant page skeleton.
