---
name: diataxis-tutorial
description: Authors and reviews Diátaxis tutorials, which are learning-oriented, hands-on lessons for beginners at study. Use when creating getting-started lessons, guided onboarding walkthroughs, or beginner labs rather than task recipes, reference sheets, or conceptual explanations.
metadata:
  category: documentation
  spec: https://diataxis.fr/tutorials/
---

# Diátaxis Tutorial

A tutorial occupies the **Action + Acquisition (study)** quadrant of Diátaxis.
It is a learning-oriented lesson that answers the beginner's question, "Can you teach me to use this?"
Like cooking with a child or leading a driving lesson, a tutorial guides a novice through a controlled, hands-on experience.
Success depends on the learner's growing confidence and familiarity rather than on a production artifact.

## When to Use This Skill

Apply this skill when the user's request matches these signals:

- A beginner needs a first hands-on encounter with a tool or workflow to build practical confidence.
- The author controls every setup variable in a safe, contrived environment before the lesson starts.
- The learner follows one linear path and expects visible feedback after every action.
- The document is a getting-started guide, onboarding lab, or introductory walkthrough.
- An existing beginner guide reads like a conceptual lecture or a task recipe and needs refactoring.

**Compass decision formula.**
Choose `diataxis-tutorial` when the material informs **action** (practical steps) and serves **acquisition** (the learner is at study).
If a request mixes tutorials with another quadrant, stop and route through `diataxis` first.

## Authoring Rules

Follow these operational rules when drafting or reviewing a tutorial:

1. **Accept full pedagogical responsibility.**
   Take charge of every step and safety guardrail.
   The learner's only obligation is to follow directions closely.

2. **Teach by doing, not by lecturing.**
   Design a structured, practical experience so the learner absorbs patterns through direct action rather than theory.

3. **Preview the destination upfront.**
   State what we will build in the opening paragraph so the learner can picture the end result before typing a command.

4. **Deliver visible results early and often.**
   Pair each unfamiliar action with an immediate, observable outcome so cause and effect stay linked.

5. **Maintain a narrative of the expected.**
   Show exact terminal or UI output after each step.
   Point out subtle system cues (`Notice that ...`) and add short recovery hints for likely slip-ups.

6. **Follow one linear path.**
   Exclude optional flags and branching workflows that ask beginners to weigh decisions they lack context to judge.

7. **Cut explanation ruthlessly.**
   Keep inline context to one concrete remark where needed.
   Move deeper concepts to linked explanation pages.

8. **Design for repetition and reliability.**
   Make steps repeatable so learners can re-run them to confirm consistent results.
   Test the complete sequence from a clean environment before publishing.

## Document Structure

Store tutorial pages under `docs/tutorial/` (such as `docs/tutorial/first-health-check.md`).
Organize every page in this five-part sequence:

1. **Title (`# H1`).**
   Specify the concrete project or beginner milestone (such as `# Build your first health check with beacon`).
   Avoid `How to ...` titles, which belong to `diataxis-how-to`.

2. **Opening paragraph.**
   State what we will build together using `In this tutorial, we will ...`.
   Avoid presumptuous phrasing like `In this tutorial, you will learn ...`.

3. **Controlled setup.**
   List minimal, fixed prerequisites with exact versions or starter fixtures so unexpected variables do not derail the learner.

4. **Numbered linear steps.**
   Group work into short chronological sections containing ordered lists (`1.`, `2.`, `3.`).
   Follow each command or edit with exact expected output and one observable cue.

5. **Repeatable check and next steps.**
   Invite the learner to run the finished result again to confirm predictable behavior.
   Link outward to `diataxis-how-to` guides for production tasks, `diataxis-reference` pages for full option tables, and `diataxis-explanation` pages for conceptual background.

## Language and Style

Adopt the voice of a patient tutor sitting beside the learner:

| Goal | Use | Avoid |
|---|---|---|
| Shared tutor voice | `we`, `we'll`, `let's`, `our` | Distant instructions or passive voice |
| Opening promise | `In this tutorial, we will build ...` | `In this tutorial, you will learn ...` |
| Linear sequencing | `First, run X. Next, open Y.` | `Alternatively`, `if you prefer`, `optionally`, `you can also` |
| Expected feedback | `You will see ...`, `Notice that ...`, `The output shows ...` | Silent steps with no observable output |
| Recovery cues | `If the output shows X, check that you saved Y.` | Leaving common errors unexplained |
| Concise context | `We use HTTPS for encrypted checks.` | `Under the hood`, `this is because`, `in theory`, `in general` |

Write short, direct sentences in active voice.
Omit filler adverbs, em dashes, and conceptual detours that break the learner's hands-on flow.

## Boundary Checks and Routing

Validate quadrant fit before drafting.
When the request belongs to another quadrant, stop and hand off to the matching skill:

| User intent or draft signal | Quadrant mismatch | Route to |
|---|---|---|
| Competent practitioner solving a real-world production task | Action + Application (work) | `diataxis-how-to` |
| Complete CLI flags, schema keys, API signatures, or option tables | Cognition + Application (work) | `diataxis-reference` |
| Architecture rationale, design trade-offs, history, or conceptual "why" | Cognition + Acquisition (study) | `diataxis-explanation` |
| Page mixing beginner walkthroughs with reference tables or long essays | Mixed quadrants (blur or bleed) | `diataxis` |

Cross-axis rule: keep tutorial pages focused on doing by linking out to `diataxis-reference` for option catalogs and to `diataxis-explanation` for background theory.

## Quality Checklist

Run these checks on every tutorial before publishing:

1. **End-to-end reliability.**
   Execute every command in a clean environment and verify that actual output matches the text verbatim.

2. **Concrete opening (`Tutorial.Opening`).**
   Verify that the first paragraph after `# H1` states what we will build or accomplish (`In this tutorial, we will ...`).

3. **Numbered steps (`Tutorial.Steps`).**
   Verify that the tutorial uses at least one ordered list (`1.`) along one linear path.

4. **Companion voice (`Tutorial.We`).**
   Verify that the prose uses first-person plural (`we`, `we'll`, `let's`, `our`).

5. **Observable feedback (`Tutorial.Expectations`).**
   Verify that the text states what the learner expects to see (`You will see`, `Notice that`, `The output shows`).

6. **Zero branching choices (`Tutorial.Options`).**
   Verify that the draft contains no `alternatively`, `optionally`, `you can also`, `if you prefer`, or `another option is`.

7. **Zero embedded lectures (`Tutorial.Explanation`).**
   Verify that the draft avoids `this is because`, `the reason is`, `under the hood`, `in theory`, `in general`, and `technically`.

8. **Automated lint check (optional).**
   In repositories configured with Vale and Diátaxis styles, run `vale docs/tutorial/<file>.md` and resolve every alert.

## References and Examples

- [Official Principles and Boundaries](./references/official-principles.md).
  Read when you need the full pedagogical theory and analogies from `diataxis.fr`, or the extended anti-pattern and boundary tables.
- [Before-and-After Rewrites and Template](./examples/before-and-after.md).
  Read when refactoring a broken tutorial or starting a new lesson from the compliant `beacon` example and reusable skeleton.
