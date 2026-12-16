---
name: diataxis-how-to
description: Authors and refactors Diátaxis how-to guides for competent users solving concrete, real-world tasks at work. Use when writing task recipes, operational procedures, troubleshooting steps, or configuration guides, rather than beginner tutorials or reference catalogs.
metadata:
  category: documentation
  spec: https://diataxis.fr/how-to-guides/
---

# Diátaxis How-to Guide

How-to guides occupy the **Action** and **Application (work)** quadrant of Diátaxis. These goal-oriented, task-driven directions take a competent user from one side of a practical problem to the other, answering "How do I accomplish X?" Like a cooking recipe, a how-to guide states the goal and prerequisites upfront, then presents ordered steps without stopping for beginner lessons or food history.

## When to Use This Skill

Select `diataxis-how-to` when the request combines **Action** (practical steps) with **Application (work)** (applying existing skill to a real task):

- The reader knows the product basics and needs to finish a concrete task.
- The content covers an operational procedure, integration workflow, configuration recipe, or troubleshooting sequence.
- The reader supplies their own environment, constraints, and judgment.
- An existing task guide has drifted into beginner lessons, design theory, or full parameter tables and needs cleanup.

**Compass formula.** Ask whether the reader needs practical **Action** to complete a real task **at work (Application)**. When both answers are yes, author the page with `diataxis-how-to`.

**Scope check.** Confirm the request targets one specific outcome. If the
request spans an entire craft (such as building a whole application), narrow
the goal to one task or split it into separate guides before writing.

## Authoring Rules

Follow these operational rules distilled from `diataxis.fr`:

1. **Write action and only action.** Tie every paragraph to executing the task. Remove history, architectural essays, and beginner exercises.

2. **Adopt the user's perspective.** Frame steps around human goals and projects instead of internal tool menus. Treat tools and commands as incidental bit-players that help finish the user's job.

3. **Assume competence and user agency.** Expect basic familiarity with the domain and tool. Let the reader supply inputs, adapt commands, and join the guide into ongoing work.

4. **Bound the scope tightly.** Target one concrete task. Start and end at practical boundaries instead of forcing an end-to-end walkthrough from scratch.

5. **Support real-world branching.** Production environments vary. Let steps fork, branch, and overlap with multiple entry and exit points when user judgment applies.

6. **Preserve cognitive flow.** Order actions to match how the practitioner thinks and works. Group steps to cut out repetitive switching between tools or contexts.

7. **Name guides for the goal.** Open every title with `How to <verb phrase>`. A set of precise titles forms a scannable capability map of the product.

8. **Delegate specifications and rationale.** Link to reference pages for complete option catalogs and to explanation pages for background context.

## Document Structure

Place how-to guides in `docs/how-to/` alongside sibling directories `docs/tutorial/`, `docs/reference/`, and `docs/explanation/`. Follow this standard page layout:

- **Title (`# H1`).** Use `How to <verb> <specific task>`. Start where the practitioner already stands and stop once the task is complete.

- **Opening paragraph.** State the exact goal right after `# H1`, starting with `This guide shows you how to ...`. Skip conceptual preambles.

- **Prerequisites (optional).** List required tools, credentials, or starting state as brief bullets before step 1.

- **Procedure.** Present ordered, imperative steps in a numbered list (`1.`, `2.`, `3.`). Place conditional branches in dedicated sub-headings or explicit `If you want X, do Y.` steps.

- **Verification.** End the procedure with a concrete command or observable signal confirming the task succeeded.

- **Related links.** Add brief inline or footer links pointing to `docs/reference/` for full option lists and `docs/explanation/` for design trade-offs.

### Branching and Entry Points

Real-world workflows fork and overlap. When environments differ:

- Keep the primary path linear for the common case.
- Introduce environment branches with `If you want X, do Y.` or dedicated sub-headings.
- Let experienced readers enter mid-procedure or exit once their step succeeds.

### Naming and Scope Check

| Quality | Example Title | Assessment |
|---|---|---|
| Good | `How to configure reconnection back-off policies` | Specific, bounded task |
| Ambiguous | `Configuring reconnection back-off policies` | Gerund blurs instruction vs. discussion |
| Poor | `Reconnection back-off policies` | Noun phrase signals reference or essay |
| Unbounded | `How to build a web application` | Whole sphere of skill, not one task |

## Language and Style

Match official `diataxis.fr` patterns and satisfy the `HowTo` Vale ruleset:

- State the objective directly with `This guide shows you how to ...`.
- Express conditional paths with `If you want X, do Y.` or `To achieve W, do Z.`.
- Delegate exhaustive parameter lists with `Refer to the X reference guide for a full list of options.`.
- Keep scope narrow by omitting every unrelated option the user might touch around `X`.

| Check (`HowTo` Rule) | Use | Avoid |
|---|---|---|
| Title (`HowTo.Title`) | `How to rotate TLS certificates` | `TLS certificates` or `Rotating TLS certificates` |
| Opening (`HowTo.Opening`) | `This guide shows you how to rotate TLS certificates.` | `In this guide, you will learn about TLS.` |
| Step voice (`HowTo.Imperative`) | `Run beacon check --strict.` | `You should run beacon check.` or `It is recommended to...` |
| Competence (`HowTo.Teaching`) | Assume baseline tool familiarity | `you will learn`, `for beginners`, `don't worry if` |
| Scope (`HowTo.Explanation`) | Link to explanation for background | `this is because`, `under the hood`, `in theory`, `historically` |
| Options (`HowTo.Reference`) | Link to reference for full specs | Markdown tables over 6 rows inside a task guide |

## Boundary Checks and Routing

Check quadrant fit before drafting. If a request belongs exclusively to another quadrant, stop and hand off to the matching skill instead of writing off-quadrant prose:

| Request Signal | Target Skill | Reason |
|---|---|---|
| Beginner lesson, safe repeatable learning path, scratch walkthrough | `diataxis-tutorial` | Serves **Action** at **study (Acquisition)** |
| Exhaustive CLI flags, API signatures, config schemas, neutral lookup facts | `diataxis-reference` | Serves **Cognition** at **work (Application)** |
| Design rationale, architecture trade-offs, history, answering "why" | `diataxis-explanation` | Serves **Cognition** at **study (Acquisition)** |
| Mixed-intent page (blur, bleed, collapse) or site-wide reorganization | `diataxis` | Classify and split content before specialist authoring |

### Refactoring Mixed Drafts

When an existing how-to guide contains bleed from other quadrants:

1. Remove beginner instruction, conceptual digressions, and exhaustive flag tables from the step sequence.
2. Replace removed material with one-line inline links to `docs/reference/` or `docs/explanation/`.
3. Hand off to `diataxis` when a draft mixes two or more quadrants evenly and
   needs a multi-page split.

## Quality Checklist

Check each item before publishing a how-to guide:

- [ ] `# H1` starts with `How to <specific verb phrase>` and names one bounded goal (`HowTo.Title`).
- [ ] First paragraph after `# H1` opens with `This guide shows you how to ...` (`HowTo.Opening`).
- [ ] Body includes at least one numbered list (`1.`, `2.`) ordered for natural workflow (`HowTo.Steps`).
- [ ] Steps use direct imperative commands (or `If you want X, do Y.` / `To achieve W, do Z.` for branches), without `You should`, `You can`, or `It is recommended to` (`HowTo.Imperative`).
- [ ] Guide omits beginner pedagogy (`you will learn`, `for beginners`, `don't worry if`) (`HowTo.Teaching`).
- [ ] Guide omits explanatory detours (`this is because`, `the reason`, `under the hood`, `historically`, `in theory`, `the design of`) (`HowTo.Explanation`).
- [ ] Tables stay at 6 rows or fewer (prefer none) and delegate full specs via reference links (`HowTo.Reference`).
- [ ] Steps execute accurately against the real product and produce the stated result.

### Automated Verification with Vale

When a repository configures Vale with the `HowTo` style, run automated checks
before merging:

```bash
vale docs/how-to/<guide-name>.md
```

Verify the command passes all seven `HowTo` checks (`Title`, `Opening`,
`Steps`, `Imperative`, `Teaching`, `Explanation`, and `Reference`) without
reporting any alerts.

## References and Examples

- [Official Principles and Boundaries](./references/official-principles.md) covers deeper Diátaxis rationale, the cooking-recipe and driving-lesson analogies, the full anti-pattern catalog, and the cross-quadrant boundary matrix. Read it when diagnosing subtle quadrant drift or explaining boundary decisions.
- [Before-and-After Examples and Template](./examples/before-and-after.md) provides non-compliant rewrites, a standalone Vale-clean `beacon` how-to guide, and a copy-ready skeleton template. Read it when refactoring mixed guides or starting a new page.
