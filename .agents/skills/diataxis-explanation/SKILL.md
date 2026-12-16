---
name: diataxis-explanation
description: Authors and refines Diátaxis explanation documents that clarify concepts, design trade-offs, background, and why systems work as they do. Use when writing conceptual guides, architecture background, design rationale, discussion topics, or answering "why" questions away from active work (not step-by-step tasks or factual lookups).
metadata:
  category: documentation
  spec: https://diataxis.fr/explanation/
---

# Diátaxis Explanation

Explanation serves **Cognition** (theoretical knowledge) during **Acquisition (study)** rather than active hands-on work. It delivers understanding-oriented clarification and discussion from a higher, wider perspective, answering reader questions such as "Can you tell me about X?" and "Why does this work this way?"

Harold McGee's *On Food and Cooking* and the idea of "reading in the bath" illustrate the mode. Both illuminate why practices work from a distance, away from active tasks, lessons, or dry lookup manuals.

## When to Use This Skill

Select this skill when a user asks for documentation that deepens conceptual understanding away from a terminal:

- Explaining why a system, protocol, or architecture takes its design.
- Discussing historical context, technical constraints, or engineering trade-offs.
- Comparing alternative approaches and weighing competing viewpoints with counter-examples.
- Connecting isolated mechanisms to broader subsystems or familiar external domains.
- Writing a conceptual guide, background essay, architecture overview, or discussion topic.

Apply the Diátaxis Compass before drafting:

| Compass Question | Explanation Answer |
|---|---|
| Does the content inform action or cognition? | Cognition (theoretical understanding) |
| Does the content serve acquisition or application? | Acquisition (study and reflection away from work) |
| Which specialist skill applies to this mode? | `diataxis-explanation` |

If either Compass answer differs, stop and consult the routing table under `## Boundary Checks and Routing`.

## Authoring Rules

Follow these operational rules distilled from the official Diátaxis specification:

1. **Maintain distance from active work.** Write for a reader reflecting away from the keyboard. Leave command recipes and setup steps out of the page.

2. **Use a discursive, wide-angle perspective.** Sit "around" the subject to bring light and context rather than inspecting one class or flag up close.

3. **Answer "why" through context and constraints.** Show the design decisions and historical pressures behind current behavior, grounded in concrete examples.

4. **Weave connections across domains.** Relate internal subsystems to each other and to outside concepts when analogies sharpen understanding.

5. **Admit opinion and weigh alternatives.** Express reasoned judgments and evaluate competing approaches instead of imitating austere reference neutrality.

6. **Unfold internal mechanics selectively.** Reveal how parts interact when exposing that mechanism clarifies why the system behaves as it does.

7. **Bound the topic on purpose.** Anchor scope around a real or imagined "why" question, or draw explicit borders around a focused area of knowledge.

8. **Delegate steps and lookups via links.** Point readers to sibling quadrants instead of embedding procedural lists or full parameter catalogs.

## Document Structure

Structure each explanation page so a reader can enter, grasp the scope, and read straight through without switching to a terminal.

- **Title.** Choose a noun phrase where an explicit or implicit "About" fits naturally, such as `About retry backoff` or `Connection pooling and TLS`. Avoid `How to` prefixes or bare CLI command names.

- **Opening paragraph.** Frame the central "why" question or conceptual tension up front and state the scope boundary of the page.

- **Body sections.** Organize around conceptual themes such as historical background, internal interactions, design trade-offs, and alternatives. Prefer narrative prose over numbered checklists or lookup tables.

- **Cross-links.** Link to `diataxis-how-to` pages for step-by-step tasks, `diataxis-tutorial` pages for guided beginner lessons, and `diataxis-reference` pages for full option or API specifications.

- **Folder placement.** Store pages under `docs/explanation/`. Teams may label the navigation section `Explanation`, `Discussion`, `Background`, `Conceptual guides`, or `Topics`.

Typical page outline:

```markdown
# About <bounded topic>
<Opening paragraph stating the "why" question and scope border>

## <Context and historical constraints>
## <How key parts interact>
## <Trade-offs and competing alternatives>
## Related documentation
```

## Language and Style

Match official Diátaxis phrasing patterns while keeping prose aligned with the Vale `Explanation` lint rules:

| Pattern | Use | Avoid |
|---|---|---|
| Causal rationale (`Explanation.Why`) | `The reason for X is because historically, Y...`, `The trade-off...`, `...so that...` | Flat descriptions that state what exists without explaining why |
| Judgment and alternatives | `W is better than Z, because...`, `Some users prefer W (because Z)...` | Neutral prose that hides trade-offs or design rationale |
| Context and mechanics | `An X in system Y is analogous to a W in system Z...`, `An X interacts with a Y as follows:` | Close-up listings of every class, field, or CLI flag |
| Non-procedural lists (`Explanation.Instruction`) | Conceptual bullets describing properties or consequences | List items starting with `Run`, `Click`, `Open`, `Install`, `Edit`, `Configure`, or `Set` |
| Compact structure (`Explanation.Reference`) | Narrative prose with zero tables (at most 6 table lines) and reference links | Full option, flag, or status-code tables inside conceptual prose |

When a repository configures Vale with the Diátaxis `Explanation` style, run automated verification on finished pages:

```bash
vale docs/explanation/
```

Verify that all three rules pass:

- `Explanation.Why` confirms explicit causal markers appear in the prose.
- `Explanation.Instruction` confirms no list item starts with an imperative command verb.
- `Explanation.Reference` confirms Markdown table lines stay at or below 6 per page.

## Boundary Checks and Routing

Validate single-quadrant fit before writing any prose.

- **Single-quadrant mismatch.** If the user request belongs solely to another quadrant, stop and hand off to the matching sibling skill.
- **Mixed-quadrant content.** If an existing page or request blends conceptual discussion with steps or lookup tables, route to `diataxis` first to classify and split the material.
- **Cognition-axis boundary.** The highest collapse risk sits between `diataxis-explanation` and `diataxis-reference`. Keep lookup facts close to the machinery in reference, and keep wide-angle rationale in explanation.

| User Intent or Draft Signal | Target Skill | Reason |
|---|---|---|
| Dry, exhaustive lookup of flags, APIs, schemas, or defaults during work | `diataxis-reference` | Shared Cognition axis, but Application (work) rather than Acquisition (study) |
| Step-by-step recipe solving a task for a competent practitioner | `diataxis-how-to` | Action + Application (work); explanation omits task instructions |
| Hands-on guided lesson leading a beginner through verified steps | `diataxis-tutorial` | Shared Acquisition (study) axis, but Action rather than Cognition |
| Page mixes background with procedures or tables, or needs site restructuring | `diataxis` | Multi-quadrant triage, blur/bleed diagnosis, and content splitting |

## Quality Checklist

Verify each criterion before publishing an explanation document:

1. **Study orientation.** A reader away from the keyboard can follow the whole page without running commands or editing files.

2. **Explicit causal rationale.** Prose includes clear "why" markers (`because`, `the reason`, `so that`, `the trade-off`, or `historically`) that satisfy `Explanation.Why`.

3. **Zero procedural drift.** The draft omits numbered task recipes and avoids list items opening with imperative command verbs (`Explanation.Instruction`).

4. **Zero reference bleed.** The draft omits exhaustive parameter, flag, or API listings and stays at or below 6 table lines (`Explanation.Reference`).

5. **Perspective and connections.** Discussion weighs trade-offs, alternatives, or cross-domain analogies rather than dryly reciting machinery facts.

6. **Bounded scope and clear title.** An explicit or implicit "About" fits the title, and the prose stays within its declared topic border.

7. **Clean lint verification.** When the workspace has Vale, `vale` passes without errors, warnings, or Diátaxis `Explanation` alerts.

## References and Examples

- [Official Principles and Boundaries](./references/principles-and-boundaries.md). Read for deeper Diátaxis theory, official analogies, anti-pattern diagnosis, and the full cross-quadrant boundary matrix.

- [Golden Explanation Example](./examples/golden-explanation.md). Read for a complete, standalone, Vale-clean explanation document written for the fictional `beacon` CLI tool.

- [Before-and-After Rewrites and Skeleton](./examples/before-and-after.md). Read when refactoring non-compliant drafts that suffer from procedural creep, reference bleed, or missing rationale, or when starting from a reusable template.

For site-wide hierarchy design, the quality model, or splitting multi-quadrant pages, defer to `diataxis`.
