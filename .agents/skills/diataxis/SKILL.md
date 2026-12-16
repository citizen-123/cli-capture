---
name: diataxis
description: Routes, classifies, audits, and restructures technical documentation using the Diátaxis framework. Use when classifying documents with the Compass or reorganizing mixed-quadrant pages, doc hierarchies, and quality gaps before invoking specialist quadrant skills.
metadata:
  category: documentation
  spec: https://diataxis.fr/
---

# Diátaxis Documentation Framework

Diátaxis is Daniele Procida's craft framework for technical documentation, built on two axes: action versus cognition, and acquisition (study) versus application (work). Those axes yield four distinct modes: tutorials, how-to guides, reference, and explanation. Use this skill to classify intent, design documentation hierarchies, audit quality, and split mixed pages before handing single-quadrant authoring to a specialist skill.

## The Compass Classifier

Apply the Compass at site, section, page, or paragraph level whenever purpose or tone feels uncertain.

| Axes | Quadrant | Orientation | User question | Specialist skill | Typical folder |
|---|---|---|---|---|---|
| Action + acquisition (study) | Tutorial | Learning-oriented | Can you guide me through a first lesson? | `diataxis-tutorial` | `docs/tutorial/` |
| Action + application (work) | How-to guide | Goal-oriented | How do I accomplish this task? | `diataxis-how-to` | `docs/how-to/` |
| Cognition + application (work) | Reference | Information-oriented | What is the exact specification? | `diataxis-reference` | `docs/reference/` |
| Cognition + acquisition (study) | Explanation | Understanding-oriented | Why does this work this way? | `diataxis-explanation` | `docs/explanation/` |

Classify any passage using the Compass decision formula:

1. If the content informs action and serves acquisition of skill (study), place it in a tutorial (`diataxis-tutorial`).
2. If the content informs action and serves application of skill (work), place it in a how-to guide (`diataxis-how-to`).
3. If the content informs cognition and serves application of skill (work), place it in reference (`diataxis-reference`).
4. If the content informs cognition and serves acquisition of skill (study), place it in an explanation (`diataxis-explanation`).

Read [Compass and Quadrant Boundaries](./references/compass-and-boundaries.md) for the craft model, the non-linear interaction cycle, and boundary diagnostics.

## Routing to Specialist Skills

Route work strictly by quadrant purity to prevent style drift and duplicated doctrine.

| Task scope | Stay or hand off | Target skill |
|---|---|---|
| Author a beginner hands-on lesson | Hand off | `diataxis-tutorial` |
| Author a goal-driven task procedure | Hand off | `diataxis-how-to` |
| Author an API, CLI, or config spec | Hand off | `diataxis-reference` |
| Author background context or trade-offs | Hand off | `diataxis-explanation` |
| Classify intent, design hierarchy, audit quality, or split a mixed page | Stay here | `diataxis` |

Follow these routing rules on every documentation request:

- **Single-quadrant authoring.** Hand off directly to the matching specialist skill (`diataxis-tutorial`, `diataxis-how-to`, `diataxis-reference`, or `diataxis-explanation`). Do not draft full quadrant pages inside `diataxis`.
- **Neighboring boundary checks.** Guard the highest-risk pairs closely. Tutorials and how-to guides both use ordered steps, yet tutorials guide beginners at study while how-to guides direct practitioners at work. Reference and explanation both convey knowledge without steps, yet reference lists dry machinery facts at work while explanation discusses concepts at study.
- **Cross-axis links.** Connect quadrants through hyperlinks instead of inline digressions. Action pages (`diataxis-tutorial`, `diataxis-how-to`) link out to `diataxis-reference` for option catalogs and `diataxis-explanation` for design rationale. Cognition pages (`diataxis-reference`, `diataxis-explanation`) link out to `diataxis-how-to` for tasks and `diataxis-tutorial` for beginner lessons.

## Map and Complex Hierarchies

Treat Diátaxis as a guide to ongoing work rather than a rigid upfront blueprint.

- **Avoid empty skeletons.** Do not create empty `tutorial/`, `how-to/`, `reference/`, and `explanation/` folders upfront. Grow directory structure bottom-up from real documents.
- **Use landing pages as signposts.** Place a Home landing page above the active modes and give each quadrant (and nested group) a contents page summarizing what lives underneath.
- **Add nested layers only after flat lists outgrow scanning.** When a mode collects too many sibling files (such as deployment targets, modules, or user personas), nest sub-sections underneath that quadrant while preserving quadrant purity on every leaf page.
- **Organize by user need.** Group tutorials, how-to guides, and explanation around user goals and topics rather than internal source layout. Mirror the product's own machinery only inside reference.

Standard top-level layout once all four modes contain live documents:

```text
docs/
├── index.md
├── tutorial/index.md
├── how-to/index.md
├── reference/index.md
└── explanation/index.md
```

Read [Map, Complex Hierarchies, and Quality Model](./references/complex-hierarchies-and-quality.md) for nested layout patterns, multi-persona trees, and growth rules.

## Functional and Deep Quality

Evaluate documentation on stacked tiers of quality, verifying functional baselines before polishing style.

### Functional quality (prerequisite)

Functional quality covers objective, independent properties that reviewers and automated checks verify directly:

- **Accuracy.** Commands, flags, outputs, and behavior match the live product.
- **Completeness.** Required prerequisites, steps, and specs appear without silent gaps.
- **Consistency.** Naming, terminology, and formatting stay uniform across pages.
- **Usefulness and precision.** Material solves real practitioner needs with exact, verifiable statements.

### Deep quality (experiential)

Deep quality shapes how documentation feels in active use:

- **Flow, rhythm, and pace.** Prose moves forward without off-quadrant interruptions or friction.
- **Anticipation and harmony.** Pages supply the next fact or cross-link right when a reader expects it, respecting whether the reader is studying or working.

Accurate and consistent documentation can still lack deep quality, yet no page achieves deep quality while facts are wrong, incomplete, or contradictory. Audit functional defects first, then refine pace and transitions.

Read [Map, Complex Hierarchies, and Quality Model](./references/complex-hierarchies-and-quality.md) for full review criteria and anti-patterns.

## Triage and Refactoring Workflow

Fix tangled documentation incrementally instead of pausing work for a full-site rewrite:

1. **Inspect what is in front of you.** Read one live page or section and tag each block with action or cognition, plus acquisition or application.
2. **Spot boundary decay.** Flag **blur** (unclear purpose), **bleed** (foreign material leaking into a page, such as architecture lore inside a how-to guide), or **collapse** (two neighboring modes merged into one page).
3. **Do one small improvement.** Pick one clear defect and separate it now. Extract one reference table into `docs/reference/`, move one conceptual digression into `docs/explanation/`, or split a beginner walkthrough from a task recipe.
4. **Link across quadrants.** Replace the extracted block with one concise contextual link to its new home.
5. **Dispatch to specialists.** Invoke the matching `diataxis-*` skill to refine each separated file to its quadrant standard.

### Triage stop checks

Verify these conditions after each incremental pass:

- Every modified page answers one primary user question from the Compass table.
- Extracted material sits in its native folder with a working relative link from the original page.
- No empty placeholder directories or stub files remain in `docs/`.

Read [Triage, Refactoring, and Worked Split](./references/triage-and-refactoring.md) for the paragraph audit rubric and a complete before-and-after split of a mixed document.

## Automated Verification with Vale

Repositories configured with Vale Diátaxis styles validate quadrant purity automatically alongside general prose checks. Map each standard folder to its matching style:

| Directory | Vale Diátaxis style | Key automated checks |
|---|---|---|
| `docs/tutorial/` | `Tutorial` | Concrete opening outcome, numbered steps, `we` voice, expected output, zero alternative branches or deep theory |
| `docs/how-to/` | `HowTo` | `How to ...` title, task-oriented opening, numbered imperative steps, compact tables, zero beginner pedagogy or theory |
| `docs/reference/` | `Reference` | Concrete code examples, zero opinions, zero procedural walkthroughs, zero recommendations |
| `docs/explanation/` | `Explanation` | Explicit causal "why" phrasing, compact tables, zero imperative step lists |

Run Vale across the documentation tree or against one target file:

```bash
vale docs/
vale docs/tutorial/first-health-check.md
vale docs/how-to/configure-retry-backoff.md
```

Review both general prose alerts and quadrant style alerts before closing a triage pass; without Vale, apply the same checks manually using each specialist skill's quality checklist.

## References

Read these companion references for deeper guidance:

- [Compass and Quadrant Boundaries](./references/compass-and-boundaries.md): read when resolving ambiguous user intent or distinguishing neighboring quadrants.
- [Map, Complex Hierarchies, and Quality Model](./references/complex-hierarchies-and-quality.md): read when structuring multi-persona documentation trees or reviewing functional versus deep quality.
- [Triage, Refactoring, and Worked Split](./references/triage-and-refactoring.md): read when auditing existing pages for blur, bleed, and collapse or reviewing a worked mixed-document split.
