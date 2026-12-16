# Compass and Quadrant Boundaries

This reference explains the theoretical foundation of Diátaxis, the relationship between the Map and the Compass, the user's non-linear cycle of interaction, and the exact boundaries separating the four quadrants.

## Etymology and the Craft Practitioner Model

The word *Diátaxis* derives from Ancient Greek *διάταξις* (`dia-`, meaning "across" or "through", and `taxis`, meaning "arrangement" or "order"). Daniele Procida chose the name to describe a systematic arrangement of technical documentation grounded in human needs rather than internal software layout.

Diátaxis models the documentation reader as a practitioner of a craft, comparable to medicine, carpentry, music, or cooking. A craft practitioner does not learn once and then work forever in a straight line. Instead, the practitioner moves back and forth across four distinct states:

- **Practicing under guidance** to acquire new skills safely (tutorial).
- **Executing real tasks** with existing competence to reach a goal (how-to guide).
- **Consulting accurate facts** while working to verify exact details (reference).
- **Reflecting away from active work** to deepen mental models and context (explanation).

## Orthogonal Axes of User Need

Every documentation need lies at the intersection of orthogonal axes:

1. **Action versus cognition** (practical versus theoretical knowledge). Action concerns "knowing how" through physical steps and hands-on contact with the machinery. Tutorials and how-to guides occupy this half. Cognition concerns "knowing that" through propositional knowledge, facts, and conceptual reasoning. Reference and explanation occupy this half.
2. **Acquisition versus application** (study versus work). Acquisition (at study) serves a reader building new skill or deeper understanding, detached from immediate production pressure. Tutorials and explanation occupy this half. Application (at work) serves a reader applying existing skill or verifying specifications to finish a real task. How-to guides and reference occupy this half.

## Map versus Compass

The Diátaxis **Map** and the Diátaxis **Compass** solve different problems:

- **The Map** provides a spatial, two-dimensional overview of the four territories, showing where modes share an axis and where boundaries lie. Use the Map when reasoning about whole-site navigation and how sections complement one another.
- **The Compass** operates as a navigational truth-table. Apply it at any level (entire repository, section, page, or paragraph) whenever prose feels muddled or pulls in two directions.

### The Four-Line Compass Decision Formula

1. Content informing **action** for **acquisition of skill (study)** belongs in a **tutorial** (`diataxis-tutorial`).
2. Content informing **action** for **application of skill (work)** belongs in a **how-to guide** (`diataxis-how-to`).
3. Content informing **cognition** for **application of skill (work)** belongs in **reference** (`diataxis-reference`).
4. Content informing **cognition** for **acquisition of skill (study)** belongs in **explanation** (`diataxis-explanation`).

## The Cycle of Interaction

Users travel around the Map in a shifting, non-linear cycle ("journey around the map"). A practitioner might start with a tutorial and move to a how-to guide for a production task. Later, the reader checks the reference pages for exact flag names and reads an explanation after an unexpected failure, before returning to a tutorial for a new subsystem.

Do not force documentation into a one-way linear pipeline (`Tutorial -> How-to -> Reference -> Explanation`). Link across quadrants generously so readers can switch modes the moment their need shifts.

## Defending Neighboring Boundaries

Quadrants that share an axis share visible traits that tempt authors to mix them. Guard these high-risk pairs first.

### Tutorials versus How-to Guides (The Action Pair)

Both modes give ordered, practical, hands-on steps and promise a working result. Because their step lists look alike, authors merge them more often than any other pair.

| Dimension | Tutorial (`diataxis-tutorial`) | How-to guide (`diataxis-how-to`) |
|---|---|---|
| User state | At study (acquiring new skills and confidence) | At work (applying competence to a real goal) |
| Agenda owner | Author/instructor chooses the lesson path | User brings a specific real-world problem |
| Environment | Contrived, controlled, safe, repeatable | Messy production world with real constraints |
| Branching and choices | Eliminated along one concrete path | Permitted when real conditions vary |
| Prior competence | Does not assume mastery of the tool | Assumes working familiarity with basics |
| Scope | End-to-end learning encounter | Bounded task from problem entry to resolution |

Merging this pair hurts both readers: learners drown in real-world choices and prerequisites, while working practitioners wade through beginner hand-holding to finish a routine task.

### Reference versus Explanation (The Cognition Pair)

Both modes transmit theoretical knowledge without numbered action steps. When unchecked, dry reference expands into rambling essays, or conceptual articles accumulate stale parameter tables.

| Dimension | Reference (`diataxis-reference`) | Explanation (`diataxis-explanation`) |
|---|---|---|
| User state | At work (verifying exact facts during a task) | At study (reflecting to build understanding) |
| Perspective | Close-up view of the machinery | Higher, wider perspective over a topic |
| Structure | Mirrors the product (commands, flags, APIs) | Follows a conceptual theme or design question |
| Tone | Austere, neutral, objective, authoritative | Discursive, contextual, open to trade-offs |
| Reading mode | Consulted for lookup, not read cover to cover | Read reflectively away from active work |

Official Diátaxis heuristics separate this pair fast:

- **Reference heuristic.** "If it is boring and unmemorable, it is probably reference."
- **Explanation heuristic.** "If you can imagine reading something in the bath, it is probably explanation."

### Cross-Axis Checks

- **Action versus cognition.** Remove conceptual digressions from tutorials and how-to guides. Replace them with links to explanation. Remove procedural step lists from reference and explanation. Replace them with links to how-to guides or tutorials.
- **Acquisition versus application.** Leave exhaustive option catalogs out of beginner onboarding and link to reference instead. Leave pedagogical exercises out of work-focused guides and link to tutorials instead.

## Boundary Routing Matrix

Use this table during intake or review to route misplaced requests to the right skill.

| Reader intent or draft symptom | Common misclassification | True quadrant | Route to |
|---|---|---|---|
| Newcomer wants a guided first project with guaranteed output | Written as a how-to guide | Tutorial | `diataxis-tutorial` |
| Experienced user needs to rotate TLS keys in production | Written as a beginner tutorial | How-to guide | `diataxis-how-to` |
| Author lists every CLI flag, default, and exit code | Placed inside a how-to guide | Reference | `diataxis-reference` |
| Author explains why exponential back-off avoids thundering herds | Embedded inside reference or a tutorial | Explanation | `diataxis-explanation` |
| Existing page mixes setup steps, flag tables, and architecture lore | Treated as one "complete guide" | Mixed (multi-quadrant) | `diataxis` (split first, then specialists) |
