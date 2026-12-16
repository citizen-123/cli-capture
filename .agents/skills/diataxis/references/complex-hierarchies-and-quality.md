# Map, Complex Hierarchies, and Quality Model

This reference details how to grow Diátaxis documentation structures from small repositories to complex multi-product trees, and how to evaluate documentation against both Functional Quality and Deep Quality.

## Bottom-Up Structure Growth

Diátaxis guides ongoing authoring work. It does not prescribe an upfront architectural template.

### Avoid Empty Four-Folder Skeletons

Do not create four empty top-level directories (`tutorial/`, `how-to/`, `reference/`, `explanation/`) before content exists. Empty placeholders misdirect readers, create maintenance debt, and turn Diátaxis into bureaucracy. As `diataxis.fr` warns, empty structures with nothing in them produce broken navigation.

Instead, start with the real pages you have, classify them with the Compass, and introduce a quadrant directory the moment real documents belong inside it.

### Basic Top-Level Map

Once all four modes contain live pages, arrange the site around a clear Home landing page:

```text
docs/
├── index.md              # Home landing page orienting readers to the four modes
├── tutorial/
│   └── index.md          # Quadrant landing page summarizing available lessons
├── how-to/
│   └── index.md          # Quadrant landing page grouped by practical goals
├── reference/
│   └── index.md          # Quadrant landing page mirroring system components
└── explanation/
    └── index.md          # Quadrant landing page listing conceptual topics
```

### Landing Pages as Signposts

Give every active quadrant and nested sub-section a short contents landing page. Each landing page summarizes what lives beneath it and states who benefits from reading it, orienting readers without forcing them to open every file to guess its purpose.

### User Needs versus Machinery Structure

Organize tutorials, how-to guides, and explanation around user goals, learning paths, and conceptual questions rather than internal module trees. Mirror the product's own machinery (CLI subcommands, configuration schemas, packages, HTTP endpoints) inside reference so practitioners can locate exact facts predictably.

## Complex Hierarchies for Large Projects

Daniele Procida retired the standalone `/complex-hierarchies/` page on `diataxis.fr` to simplify site guidance, while retaining its core scaling principles across the framework. Apply those principles when a project outgrows flat quadrant lists.

### Nested Sub-Sections Under a Quadrant

When a flat list under one quadrant becomes hard to scan (such as dozens of installation or deployment recipes), add nested layers underneath that quadrant while preserving quadrant purity on every leaf page:

```text
docs/how-to/
├── index.md              # How-to guides overview
└── install/
    ├── index.md          # Install landing page comparing targets
    ├── local.md          # How to install locally
    ├── docker.md         # How to install with Docker
    ├── vm.md             # How to install on a VM
    └── linux-container.md
```

Notice that `install/index.md` acts as a signpost, and every child page remains a pure how-to guide.

### Multi-Persona and Multi-Component Trees

Large platforms often serve distinct audiences (end users, operators, extension developers, contributors) or multiple independent components. Choose between these layouts to preserve Diátaxis separation:

1. **Quadrant-first, persona-second.** Place audience sub-sections inside each quadrant (`docs/how-to/operators/`, `docs/how-to/contributors/`) when personas share most reference material and concepts.
2. **Product-first, quadrant-second.** Place a self-contained four-mode tree under each major product or persona portal (`docs/operator-guide/{tutorial,how-to,reference,explanation}/`) when audiences use separate tooling and rarely cross over.

Never blend two modes inside a leaf page to shorten a directory tree. Depth is acceptable when logical. Mixed intent is not.

### Guardrails Against Over-Fragmentation

Do not invent multi-level folders for three files. Add a nested directory only when a flat contents page fails to orient readers in one scan.

## Functional Quality versus Deep Quality

Diátaxis defines documentation excellence across two dependent layers.

### Functional Quality (Objective Prerequisite)

Functional quality consists of independent, objective properties that reviewers and automated checks verify directly:

- **Accuracy.** Commands, flags, outputs, and behavior match the live product.
- **Completeness.** Required prerequisites, steps, and specifications are present with no silent gaps.
- **Consistency.** Naming, terminology, formatting, and conventions stay uniform across pages.
- **Usefulness.** Material solves real practitioner needs instead of documenting trivia.
- **Precision.** Statements are exact, unambiguous, and verifiable.

Failure in functional quality is immediately visible (a broken command, a missing flag, a wrong default) and erodes trust on first contact.

### Deep Quality (Experiential Excellence)

Mechanical checks cannot measure deep quality, yet readers feel its presence right away:

- **Flow.** Sentences and sections move forward without detours or friction.
- **Rhythm and pace.** Information arrives at the speed a reader can follow while studying or working.
- **Anticipation.** Like a helpful assistant handing you the exact tool before you ask for it, the page supplies the next fact or cross-link right when a reader expects it.
- **Harmony with human needs.** Prose respects whether the reader is studying or working, acting or reflecting.

### The Dependency Rule

As `diataxis.fr` states, documentation can be accurate, complete, and consistent without achieving excellence, yet it can never achieve deep quality without first being accurate, complete, and consistent.

Audit in strict order:

1. Fix broken facts, gaps, terminology mismatches, and lint failures (**Functional Quality**).
2. Remove off-quadrant interruptions, tighten pacing, and add well-timed cross-links (**Deep Quality**).

## Structural and Quality Anti-Patterns

| Anti-pattern | Failure mode | Remediation |
|---|---|---|
| Empty four-folder skeleton | Dead landing pages and premature taxonomy overhead | Create each quadrant directory only when real content moves into it |
| Top-down "big bang" rewrite | Stalls delivery and introduces stale drafts | Improve existing pages iteratively one change at a time |
| Machinery-driven top-level navigation | Forces users to know internal code layout to find tasks | Organize tutorials, how-to, and explanation by user need; place machinery layout in reference |
| Inline theory inside action steps | Breaks rhythm and pace for doing-oriented readers | Move rationale to `docs/explanation/` and insert one concise link |
| Linear pipeline assumption | Traps returning practitioners in beginner flows | Link freely across quadrants to support the non-linear interaction cycle |
| Polishing prose over broken facts | Chases deep quality without functional quality | Verify every command, output, and default before editing style |
| Premature nested hierarchies | Adds click depth without improving findability | Leave quadrant folders flat until list length degrades scanning |
