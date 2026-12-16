# Diátaxis How-to Guides: Official Principles and Boundaries

This reference distills the official Diátaxis guidance from [How-to guides](https://diataxis.fr/how-to-guides/) and [The difference between a tutorial and a how-to guide](https://diataxis.fr/tutorials-how-to/).

## Placement on the Diátaxis Map

Diátaxis organizes technical documentation across two intersecting axes:

- **Action vs. Cognition.** Practical "knowing how" (hands-on steps) contrasted with theoretical "knowing that" (facts and conceptual understanding).
- **Application (work) vs. Acquisition (study).** Applying existing skills to finish real work contrasted with studying to gain new skills or deepen understanding.

How-to guides occupy **Action x Application (work)**. They share the Action axis with tutorials and the Application axis with reference documentation, while sitting diagonally opposite to explanation. Diátaxis notes that crossing or blurring boundaries between these four quadrants causes most structural failures in technical documentation.

## Core Principles

### Action and Only Action

How-to guides direct execution and nothing else. While working, a practitioner needs reliable directions to move safely from one side of a problem to the other. Explanatory detours, design philosophy, and beginner exercises interrupt work and belong in linked pages.

### User Perspective Over Machinery

Write from the perspective of human needs, goals, and projects rather than tool architecture. A common failure is "taking the machinery through its motions" by organizing guides around every command or menu item a tool exposes. In a strong how-to guide, tools appear as incidental bit-players that act as the means to the user's end, except when the user's goal naturally centers on one subsystem.

### Competence and User Agency

The reader knows the target outcome and brings baseline competence, a specific environment, and personal judgment. Unlike a tutorial where the author sets the agenda, the reader sets the agenda in a how-to guide.

### Complexity and Flexibility

Problems in production rarely yield one straight line. Effective how-to guides allow step sequences to fork, branch, and overlap. They support multiple entry and exit points and rely on the reader's judgment to select the right branch for their context.

### Practical Usability Over Completeness

A how-to guide does not need to cover an entire end-to-end lifecycle. Start and end at practical points, trusting the reader to connect the procedure to ongoing work. Omit exhaustive options, background theory, and scratch setup.

### Logical Sequence and Cognitive Flow

Order actions so each step leads reliably to the next. Ground that sequence in how the user thinks and works rather than how the codebase is structured. Strong flow prevents jarring, repeated context switches across editors, terminals, and consoles.

### Precise Naming and the Capability Map

Title every guide so the heading states the exact goal using the unambiguous `How to <task>` form. Keep scope bounded to a specific task (such as `How to configure reconnection back-off policies`) instead of an open-ended domain (such as `How to build a web application`). Together, a well-named collection of how-to guides forms a clear map of what the product can achieve and is often the most-read section of a documentation set.

### Delegation Through Links

Never duplicate exhaustive option lists or embed "why" essays inside a procedure. Link out to reference pages for complete parameter specifications and to explanation pages for architecture and trade-offs.

## Analogies and Mental Models

### Cooking Recipe (Primary Analogy)

A how-to guide works like a cooking recipe:

- It answers a concrete practical question ("How do I make X?" or "What can I make with Y?").
- It states the goal clearly and lists ingredients (prerequisites), then gives an ordered sequence of actions.
- Even following a recipe requires basic competence (how to chop, sauté, or read oven temperatures).
- It cuts out culinary history, nutrition science, and beginner lessons during execution.

### Cooking Lesson (Contrast with Tutorials)

Guiding a child to cook is a tutorial rather than a recipe. The instructor builds confidence, enjoyment, and baseline familiarity through a safe, guided encounter instead of rushing to produce a dish. A recipe cannot substitute for a cooking lesson, and a cooking lesson frustrates an experienced cook who needs dinner on the table.

### Driving Lesson (Contrast with Tutorials)

A driving lesson develops a beginner's capability under instructor guidance in a safe setting. Getting from point A to point B is a goal-oriented task (a how-to guide). Conflating the two produces documentation that fails both audiences.

## Anti-Pattern Catalog

| Anti-Pattern | Symptom | Harm | Fix |
|---|---|---|---|
| Tool-centric walkthrough | Sections mirror UI menus or CLI subcommands ("taking the machinery through its motions") | Readers cannot map product features to their actual problem | Rewrite around the user's real-world goal and keep tools incidental |
| Explanatory bloat | Paragraphs explain history, internals, or design trade-offs mid-procedure | Slows down practitioners at work and buries direct steps | Extract rationale into `docs/explanation/` and add an inline link |
| Tutorial hand-holding | Uses "you will learn" phrasing or forces scratch setup | Frustrates competent users who already have a working environment | Assume baseline competence and move beginner lessons to `docs/tutorial/` |
| Reference duplication | Carries exhaustive flag tables or full API parameter listings | Turns a focused recipe into a bloated, stale spec | Keep only task-relevant options and link to `docs/reference/` |
| Unbounded scope | Titles cover a whole craft (`How to build a web application`) | Cannot deliver concrete, reliable steps | Split into bounded, verifiable tasks (`How to configure back-off`) |
| Ambiguous or vague titles | Uses noun phrases (`Application performance monitoring`) or gerunds (`Integrating APM`) | Fails to signal practical instructions and weakens the capability map | Rename to `How to <verb> <specific task>` |
| Disjointed workflow | Forces repeated jumping across unrelated screens and tools | Breaks cognitive flow and invites mistakes | Reorder steps around the practitioner's natural workflow |
| Forced artificial linearity | Hides legitimate environment variations inside one rigid path | Fails in production setups with differing constraints | Introduce clear conditional branches (`If you want X, do Y.`) |

## Cross-Quadrant Boundary Matrix

| Dimension | How-to Guide (`diataxis-how-to`) | Tutorial (`diataxis-tutorial`) | Reference (`diataxis-reference`) | Explanation (`diataxis-explanation`) |
|---|---|---|---|---|
| **Axes** | Action x Application (work) | Action x Acquisition (study) | Cognition x Application (work) | Cognition x Acquisition (study) |
| **Orientation** | Goal-oriented | Learning-oriented | Information-oriented | Understanding-oriented |
| **User question** | "How do I accomplish X?" | "Can you guide me through getting started?" | "What are the exact specs of X?" | "Why does X work this way?" |
| **Who sets agenda** | The user (real problem) | The author or instructor | The machinery's structure | The author (topic discussion) |
| **Assumed skill** | Basic competence | Beginner | Any practitioner looking up facts | Any reader seeking context |
| **Form** | Ordered steps with branching | Safe, repeatable end-to-end lesson | Dry, neutral, exhaustive facts | Discursive prose and connections |
| **Primary analogy** | Cooking recipe | Guiding a child to cook | Map, encyclopedia, data sheet | *On Food and Cooking* (reading in the bath) |

### Key Boundary Notes

- **How-to Guides vs. Tutorials (Highest Collapse Risk).** Both consist of hands-on step sequences that promise a successful outcome. Separate them by user context: study (building skill and confidence safely) versus work (solving a concrete problem with agency and judgment).
- **How-to Guides vs. Reference.** Both serve users at work, and readers move between them constantly. Reference strictly describes the machinery neutrally and completely. How-to guides prescribe goal-directed sequences and favor practical usability over completeness.
- **How-to Guides vs. Explanation.** These quadrants sit opposite on both axes. Never explain "why" inside a how-to guide. Link to an explanation page so the practitioner can read it later at study.

## Official Language Patterns and Naming Rubric

### Approved Phrasing

- **Objective statement.** `This guide shows you how to ...`
- **Conditional imperatives.** `If you want x, do y.` and `To achieve w, do z.`
- **Reference delegation.** `Refer to the x reference guide for a full list of options.`
- **Scope discipline.** Do not pollute a practical how-to guide with every possible thing the user might do related to `x`.

### Title Quality Rubric

- **Good.** `How to integrate application performance monitoring` (signals step-by-step instructions for a concrete task).
- **Bad.** `Integrating application performance monitoring` (ambiguous, because it could imply deciding whether to integrate).
- **Poor.** `Application performance monitoring` (vague, because it could be an overview, policy, or conceptual essay).

### Bounded vs. Unbounded Scope

- **Bounded.** `How to configure reconnection back-off policies`
- **Unbounded.** `How to build a web application`

## Vale Rule Mapping

| Vale Rule | Level | Diátaxis Principle | Compliance Requirement |
|---|---|---|---|
| `HowTo.Title` | warning | Clear goal naming | `# H1` starts with `How to <verb>` (prefer `How to ...` over gerunds) |
| `HowTo.Opening` | warning | Upfront objective | First paragraph after `# H1` states what the guide shows (`This guide shows you how to ...`) |
| `HowTo.Steps` | warning | Logical sequence of action | Include at least one numbered list (`1.`, `2.`) |
| `HowTo.Imperative` | suggestion | Direct instructions | Write steps as direct commands (or `If you want X, do Y.` / `To achieve W, do Z.` for branches), not `You should/can/...` or `It is recommended to` |
| `HowTo.Teaching` | warning | Assume competence | Omit `you will learn`, `learn how to`, `let's learn`, `don't worry if`, `for beginners` |
| `HowTo.Explanation` | suggestion | Action and only action | Omit `this is because`, `the reason`, `under the hood`, `in theory`, `historically`, `the design of` |
| `HowTo.Reference` | suggestion | Delegate specs to reference | Keep Markdown tables at 6 rows or fewer and link to reference |
