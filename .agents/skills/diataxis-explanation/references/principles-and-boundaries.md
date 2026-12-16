# Official Diátaxis Explanation Principles and Boundaries

This reference expands the operational rules in [the explanation skill](../SKILL.md) with core theory, official analogies, language patterns, anti-patterns, and quadrant boundaries from [Diátaxis Explanation](https://diataxis.fr/explanation/) and [Reference and Explanation](https://diataxis.fr/reference-explanation/).

## Core definition and etymology

In Diátaxis, explanation occupies the **Cognition + Acquisition (study)** quadrant. It is understanding-oriented documentation that clarifies and discusses a subject from a higher, wider vantage point. Rather than staying close to the machinery while a practitioner completes a task, explanation steps back to illuminate context, history, design choices, and relationships.

The word "explanation" traces back to unfolding or laying flat what sits hidden in the folds. Strong explanatory writing brings implicit assumptions, constraints, and shared mental frameworks into the open.

Explanation is not an optional luxury. It maintains distance from hands-on work while weaving fragmented operational facts into a coherent whole so practitioners can master their craft without anxiety.

## Official analogies

Diátaxis uses two primary analogies to anchor the tone and setting of explanation:

- **Harold McGee's *On Food and Cooking* (1984).** McGee places food and cooking in the wider context of chemistry, biology, history, and culture to explain why kitchen techniques work. The book focuses on culinary science and cultural history rather than recipes, cooking lessons, or reference tables. Readers come away understanding *why* searing browns meat or *why* emulsions break, which makes them stronger cooks later.
- **"Reading in the bath."** Diátaxis notes that explanation is the only documentation mode suited for reading in the bath. A reader should follow and reflect on the entire piece away from a terminal, IDE, or live system. If a page forces the reader to open a laptop and execute commands, procedural instructions have leaked into explanation.

## Core principles

### Clarification and discussion

Write in a discursive tone that opens a topic up for reflection. Sit "around" the subject to discuss its broader context, implications, history, and possibilities. Avoid terse specification prose and imperative task checklists.

### Make connections

Weave a web of understanding by connecting ideas inside the system and across outside domains. Comparing an unfamiliar subsystem to a concept the reader already understands (such as comparing HTTP retry backoff to network collision avoidance) accelerates comprehension far faster than isolated definitions.

### Explain "why" through context and constraints

Reveal why the software works as it does. Cover the design decisions, historical pressures, backward-compatibility constraints, and operational trade-offs that produced the current behavior. Ground abstract reasoning in concrete examples so the reader sees how principles play out in everyday systems.

### Admit opinion, perspective, and alternatives

Every human-made system reflects judgment, taste, and standpoint. Unlike austere reference documentation, explanation expresses reasoned opinions and weighs competing alternatives with counter-examples. Showing why the authors chose approach A over approach B helps readers judge when a different trade-off fits their own constraints.

### Bound scope on purpose

Tutorials inherit their boundary from what a learner needs to experience, how-to guides from a concrete task, and reference from the surface area of the machinery itself. Explanation lacks a closed external edge, so unbounded topics sprawl into meandering essays.

Limit scope using either method below:

- Anchor the page around a real or imagined **"why" question**, such as "Why does the verifier fail fast on TLS errors instead of retrying?"
- Draw explicit borders around a reasonable area of knowledge in the opening paragraph and delegate adjacent topics to linked pages.

### Alternative section names

Teams do not have to title the navigation section `Explanation`. Diátaxis recognizes five interchangeable labels depending on domain tone:

- `Explanation`
- `Discussion`
- `Background`
- `Conceptual guides`
- `Topics`

Regardless of navigation label, keep explanation housed in its own dedicated area (such as `docs/explanation/`) rather than burying long conceptual essays inside reference pages or step-by-step guides.

## Official language patterns

Diátaxis recommends specific phrasing stems that signal clarification, judgment, analogy, and internal illumination:

| Purpose | Canonical phrasing pattern |
|---|---|
| Explain historical or causal rationale | `The reason for X is because historically, Y...` |
| Express reasoned judgment or opinion | `W is better than Z, because...` |
| Supply cross-domain context via analogy | `An X in system Y is analogous to a W in system Z. However...` |
| Weigh competing approaches evenly | `Some users prefer W (because Z). This can be a good approach, but...` |
| Unfold internal mechanics | `An X interacts with a Y as follows:` |
| Match reader intent | Answers `"Can you tell me about X?"` or `"Why?"` |
| Title convention | Implicit or explicit `"About ..."` (such as `About connection pooling`) |

## Anti-patterns catalog

1. **Absorbing other quadrants.** Explanation has a natural gravitational pull that draws in practical steps and API descriptions. Resist that pull by moving instructions to `diataxis-how-to` or `diataxis-tutorial` and moving parameter specs to `diataxis-reference`.
2. **Creeping procedural steps.** Putting runnable commands or numbered task checklists inside conceptual prose disrupts reflective study and turns explanation into a half-baked how-to guide.
3. **Reference dumps inside discussion.** Adding exhaustive option tables or close-up class descriptions forces study-mode readers to wade through lookup material while scattering authoritative reference facts.
4. **False neutrality.** Stripping out opinion, trade-offs, and alternatives out of a mistaken belief that all technical writing requires reference austerity leaves readers with flat descriptions that fail to answer "why."
5. **Unbounded sprawling essays.** Writing without a framing question or declared scope produces wandering articles that mix unrelated architectural topics and never reach a conclusion.
6. **Treating explanation as a low-priority extra.** Omitting explanation leaves practitioners memorizing disconnected recipes and flags without grasping the principles underneath.

## Cross-quadrant boundary matrix

The sharpest collapse risk sits along the shared **Cognition** axis between `diataxis-explanation` and `diataxis-reference`. Use this matrix to keep all four quadrants distinct:

| Dimension | `diataxis-explanation` | `diataxis-reference` | `diataxis-tutorial` | `diataxis-how-to` |
|---|---|---|---|---|
| **Axes** | Cognition + Acquisition (study) | Cognition + Application (work) | Action + Acquisition (study) | Action + Application (work) |
| **Orientation** | Understanding-oriented | Information-oriented | Learning-oriented | Goal-oriented |
| **Reader setting** | Away from active work ("in the bath") | Mid-task lookup at the keyboard | Guided study session at the keyboard | Practical task execution at work |
| **Perspective** | High, wide-angle over a topic | Close-up on the machinery | Safe, curated path for a beginner | Direct route for a competent user |
| **Structure** | Bounded topic or "why" question | Mirrors the product architecture | Ordered lesson with verified outputs | Ordered steps solving one problem |
| **Tone** | Discursive, reflective, admits opinion | Dry, austere, neutral, factual | Encouraging, shared ("we"), concrete | Direct, imperative, practical |
| **Failure mode when mixed** | Bleeds into steps or lookup tables | Bloats with history and advice | Overwhelms learners with theory | Bogs down workers with pedagogy |
| **Cross-link direction** | Link to how-to, tutorial, and reference | Link to explanation for "why" | Link to explanation for deeper theory | Link to explanation for background |

### Comparing explanation and reference

Both quadrants deliver theoretical knowledge ("knowing that") rather than practical steps ("knowing how"), which causes authors to merge them. Distinguish them by **distance** and **user context**:

- **Reference is close-up and work-oriented.** It describes the machinery itself (commands, fields, return codes, schemas) with precision and certainty so a practitioner can verify a fact in seconds and return to work.
- **Explanation is wide-angle and study-oriented.** It steps back from individual symbols to discuss design trade-offs and system relationships so a reader builds lasting understanding.

If a paragraph answers "What values does this flag accept?" route it to `diataxis-reference`. If it answers "Why does this feature exist and when should I prefer an alternative design?" keep it in `diataxis-explanation`. When one document tries to do both, invoke `diataxis` to split it.

## Automated validation with Vale

Repositories that enforce Diátaxis rules with Vale apply three checks to `docs/explanation/*.md`:

- **`Explanation.Why` (suggestion).** Requires at least one explicit causal marker (`because`, `the reason`, `in order to`, `this is why`, `which is why`, `so that`, `the trade-off`, or `historically`). A page without causal markers often describes machinery instead of explaining it.
- **`Explanation.Instruction` (warning).** Flags list items opening with imperative verbs (`run`, `click`, `open`, `install`, `type`, `enter`, `select`, `press`, `create`, `edit`, `save`, `restart`, `configure`, `set`). Move procedural steps to `docs/how-to/`.
- **`Explanation.Reference` (suggestion).** Caps table lines in Markdown at 6 per page. Replace full option or API tables with concise prose and a link to `docs/reference/`.

Run `vale docs/explanation/` after drafting to verify both Diátaxis purity and general prose quality.
