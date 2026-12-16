# Official Diátaxis Reference Principles and Boundaries

This reference compiles the canonical Diátaxis specification for reference documentation from [diataxis.fr/reference/](https://diataxis.fr/reference/) and [diataxis.fr/reference-explanation/](https://diataxis.fr/reference-explanation/).

## Core Definition and Map Coordinates

Reference documentation consists of technical descriptions of the machinery and how to operate it. On the two-axis Diátaxis map, reference occupies:

- **Knowledge axis.** Cognition (theoretical, propositional knowledge rather than physical step-by-step action).
- **User context axis.** Application (serving a practitioner at work rather than a learner at study).
- **Orientation.** Information-oriented and product-led.

Readers do not read reference documentation cover to cover or for enjoyment. They consult it rapidly during active work to confirm a signature, flag, default, constraint, or error code. Because practitioners base concrete decisions on what they look up, reference delivers truth and certainty: a firm platform on which users can stand while working.

## Official Analogies

Diátaxis uses four concrete analogies to anchor the character of reference material:

- **A map.** A map tells you what you need to know about the territory without going out to survey the territory yourself. Reference serves the same function for a software system and its internal machinery, mirroring its real structure faithfully.
- **An encyclopedia, dictionary, or phone directory.** Structured for fast, objective lookup across thousands of entries without cognitive overload. A cook looks up liquorice in an encyclopedia for factual properties rather than reading entries in sequence.
- **Food packaging (nutrition labels and ingredient lists).** The factual panel on food packaging lists ingredients, nutritional figures, and storage limits in a standardized format, often governed by law. Recipes, opinions, and marketing claims do not belong on that label, where fluff or inaccuracy creates real safety risks.
- **A tidal chart.** Tables of tide times and water heights are reference material consulted at work. An article explaining why tides exist and how lunar gravity drives them belongs to explanation.

## Core Authoring Principles

### Describe and Only Describe

Neutral, succinct, orderly description is the only job of a reference page. Keep out procedural task instructions, beginner lessons, opinions, speculation, narrative arcs, and discursive rationale. If a sentence advises the reader what to do next or debates design trade-offs, move it out of reference.

### Mirror the Structure of the Machinery

Align reference documentation directly with the architecture of the product or codebase: packages, modules, classes, functions, API resources, configuration schemas, and CLI sub-commands. A 1:1 mapping lets readers move between code and documentation without translation and exposes undocumented components immediately.

### Adopt Standard Patterns

Apply one repeatable template across sibling entries with matching heading order, signature layout, parameter tables, default notation, return types, and error catalogs. Predictable formatting removes stylistic surprises and speeds up scanning under time pressure.

### Guarantee Accuracy, Completeness, and Currency

Every documented symbol, default value, limit, and error condition must match live code. Incomplete or stale facts break user trust and force practitioners to read source code instead of documentation.

### Provide Concise Illustrative Examples

Include short, valid examples (such as a command invocation, request payload, or configuration block) to show syntax and behavior in context. Keep examples minimal. An example that expands into multi-step coaching or commentary drifts into a how-to guide or tutorial.

### Maintain an Austere, Neutral Tone

Write dry, declarative, matter-of-fact prose. Reference stays unconcerned with the user's broader project goal. State facts, list options, and declare hard constraints or safety warnings plainly (`must`, `must not`, `never` are appropriate for strict operational rules).

### Understand the Automation Caveat

Reference is the quadrant best suited to automatic generation from source code, docstrings, type signatures, or OpenAPI and JSON schemas. Generation helps keep facts synchronized with the machinery. Even complete auto-generated API docs still cover only one of the four Diátaxis modes: they do not replace tutorials, how-to guides, or explanation, and they often require hand-authored warnings, limits, and minimal usage examples.

## Boundary Matrix and Collapse Prevention

Neighboring quadrants share one axis with reference, creating pull toward blur and collapse. Separate mixed material strictly and connect pages with outbound links.

| Neighboring quadrant | Shared axis | Diverging axis | Official heuristic and contrast | Routing rule |
|---|---|---|---|---|
| `diataxis-explanation` | Cognition (theoretical) | Study vs. Work | Reference is "boring and unmemorable" (lists, tables, tidal charts). Explanation is "reading in the bath" (discursive context, tidal physics). | Keep facts in reference. Link to `docs/explanation/` for "why", history, and trade-offs. |
| `diataxis-how-to` | Application (at work) | Action vs. Cognition | Reference is product-led and neutral. How-to guides are user-led recipes solving a concrete real-world problem from start to finish. | Keep exhaustive flag and option tables in reference. Link from `docs/how-to/` instead of duplicating specs. |
| `diataxis-tutorial` | None (opposite) | Both axes diverge | Reference serves a working practitioner consulting facts. Tutorials guide a beginner safely through a hands-on lesson to acquire skills. | Never narrate a lesson inside reference. Link beginners to `docs/tutorial/`. |

## Language Patterns and Vale Enforcement

Official Diátaxis reference language relies on three sentence patterns:

1. **Behavior statements.** "The default logging configuration inherits Python's defaults and lives at `django.utils.log.DEFAULT_LOGGING`."
2. **Complete enumerations.** "Sub-commands are `init`, `check`, and `validate`."
3. **Strict operational rules.** "Target URLs must use `http` or `https`. Never pass unescaped credentials on the command line."

Repositories using Vale with the Diátaxis `Reference` style verify these rules mechanically:

| Vale rule | Level | What it enforces | Fix when triggered |
|---|---|---|---|
| `Reference.Examples` | Suggestion | Requires at least one fenced or indented code block per page. | Add a short, valid syntax, CLI, or config snippet. |
| `Reference.Instruction` | Error | Flags advice phrases (`you should`, `we recommend`, `it is recommended`, `best practice`, `it is a good idea`). Allows hard constraints (`must`, `never`). | Rewrite as a neutral fact or strict constraint, or move the advice to a how-to guide. |
| `Reference.Opinion` | Warning | Flags subjective judgments (`unfortunately`, `simply`, `easily`, `it is easy to`, `obviously`, `of course`, `powerful`, `convenient`). | Delete the adjective or adverb and state the measurable behavior. |
| `Reference.Walkthrough` | Warning | Flags guided narration (`in this section we`, `let's`, `now we`, `as we saw`, `next you will`). | Replace narrative transitions with direct headings, lists, and declarative facts. |

## Anti-Pattern Catalog

1. **Procedural drift.** Embedding multi-step task workflows or advice inside an API or CLI reference page. *Fix.* Extract steps into `docs/how-to/` and link to them.
2. **Conceptual bleed.** Inserting essays about architecture rationale, history, or design trade-offs alongside option tables. *Fix.* Move the discussion to `docs/explanation/` and link to it.
3. **Inconsistent entry structure.** Using bullets for flags on one page, tables on another, and prose paragraphs on a third. *Fix.* Enforce one uniform page template across `docs/reference/`.
4. **Task-led organization.** Grouping API symbols or flags by arbitrary user stories instead of the product's actual module or command tree. *Fix.* Reorganize pages to mirror the machinery 1:1.
5. **Stale or ambiguous facts.** Leaving defaults, units, types, or error codes undocumented or out of sync with code. *Fix.* Verify specs against live code or generate schema tables from source.
6. **Auto-generated docs treated as the whole manual.** Publishing generated API docs with no tutorials, how-to guides, or explanation, and without concise examples or warnings. *Fix.* Add hand-authored examples and constraints to reference, and build the other three quadrants separately.
7. **Missing or bloated examples.** Omitting code examples altogether, or turning an example into a multi-paragraph guided tutorial. *Fix.* Provide one or two minimal, runnable snippets showing syntax and expected structure.
