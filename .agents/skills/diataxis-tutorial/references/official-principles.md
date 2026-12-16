# Diátaxis tutorial official principles and boundaries

This reference distills the official Diátaxis tutorial specification from `https://diataxis.fr/tutorials/` and `https://diataxis.fr/tutorials-how-to/`.
Consult it when calibrating tutorial pedagogy or diagnosing subtle quadrant blur.

## Core definition and two-axis position

In Diátaxis, a tutorial occupies the **Action + Acquisition (study)** quadrant.
It is a practical, learning-oriented lesson for a user who is at study rather than at work.
Instead of helping a practitioner finish a real-world production task, a tutorial takes a beginner by the hand through a safe, controlled, instructor-designed encounter.
The goal is to build practical familiarity and confidence through direct hands-on action.

## Foundational pedagogical concepts

### The obligation of the teacher

A tutorial creates an asymmetric teacher-student contract.
Almost all responsibility rests on the author.
The author chooses what the learner encounters and verifies that every ordered step succeeds safely.
The learner's only obligation is to remain attentive and follow instructions closely.

### The first rule of teaching (do not try to teach)

An effective tutorial author does not lecture or transmit abstract theory.
Instead, the author designs a concrete, structured experience that enables the learner to learn by doing.
Understanding grows out of successful hands-on practice rather than prose lectures.

### Required to be present, condemned to be absent

Written tutorials face a defining paradox.
A live instructor watches the student and rescues a stalled session as soon as someone mistypes a command.
A documentation author cannot sit beside the learner.
Because the author is absent, the written lesson alone bears the full pedagogical burden of guidance, observable feedback, recovery cues, and end-to-end reliability.

### The magic spell of learning

When a beginner works through hands-on study, they enter a focused, immersive rhythm that Diátaxis calls "the magic spell of learning."
Injecting abstract theory, design debates, or alternative workflows snaps the learner out of doing and breaks that spell.
Keep the learner inside the concrete flow from start to finish.

### The feeling of doing

Skilled practitioners experience a fluid alignment of purpose, action, thinking, and result.
Diátaxis calls this "the feeling of doing."
A tutorial acts as a cradle where beginners first taste that confident rhythm.
Repeatable steps let learners run an exercise again, see the same result happen reliably, and internalize that they can operate the tool themselves.

### The one-way direction of learning

Learning moves strictly in one direction: from the concrete and particular toward the general and abstract.
Humans build mental models organically by manipulating concrete examples first.
Starting with broad generalizations or architectural abstractions reverses that natural direction and slows acquisition.

### The problem with tutorials

Diátaxis observes that tutorials are often the weakest part of a documentation set.
They are hard to write well because they demand full end-to-end verification in clean environments without live instructor rescue.
Authors also routinely confuse tutorials with how-to guides.

## Operational principles from `diataxis.fr`

1. **Show the learner where they are going.**
   Open with a clear picture of the finished outcome (`In this tutorial, we will ...`) so the learner sees what they are building before starting.
2. **Deliver visible results early and often.**
   Connect every unfamiliar action to an immediate, comprehensible result so cause and effect reinforce each other rapidly.
3. **Maintain a narrative of the expected.**
   Relieve the learner's constant question ("Did that work?") with explicit feedback, exact terminal or UI output, and diagnostic recovery cues (`If the output does not show X, check that you saved Y.`).
4. **Point out what the learner should notice.**
   Draw quiet attention to subtle environmental cues (such as a changed shell prompt or a newly created file) that absorbed novices overlook.
5. **Target the feeling of doing.**
   Keep purpose, action, thinking, and result tightly coupled in every exercise.
6. **Encourage and permit repetition.**
   Make exercises safe to repeat so learners can re-run successful steps and confirm predictable behavior.
7. **Cut explanation ruthlessly and focus on the concrete.**
   Restrict inline context to one brief concrete remark where strictly needed (`We use HTTPS for encrypted checks.`), and move deeper theory to explanation pages.
8. **Ignore options and alternatives.**
   Present one clear, unambiguous path.
   Omit optional flags, branching choices, and alternate setups to keep cognitive load low.
9. **Aspire to perfect reliability.**
   Confidence builds layer by layer and breaks after one failed step.
   Test the complete lesson sequentially from a clean state so following the text yields the exact promised result.

## Official analogies

| Analogy | What it illustrates | Boundary lesson |
|---|---|---|
| **Cooking with a child** | Success is what the child gains in confidence and basic skills (washing hands, measuring, holding a spoon) rather than a restaurant-grade dish. Even a short, partial session succeeds if the child finishes proud and eager to continue. | Contrasts with a **cooking recipe** (how-to guide), which targets an end dish for someone who already knows how to cook. |
| **Driving lesson** | The instructor chooses quiet streets and guides the student step by step to build safe habits rather than to reach a destination. | Contrasts with looking up directions to an address or changing a flat tire (how-to guides for a competent driver at work). |
| **Food and cooking quartet** | Cooking with a child illustrates a **Tutorial**. A recipe illustrates a **How-to guide**. Harold McGee's *On Food and Cooking* illustrates **Explanation**. A nutrition label or conversion chart illustrates **Reference**. | Shows why a beginner cannot substitute a recipe for a lesson or a science book for hands-on practice. |
| **Granular instrument training** | In medical or technical training, a novice lesson spells out basic physical mechanics (how to hold an instrument, where to place fingers, how hard to press) that a practitioner guide omits. | Explains why tutorials state explicit micro-steps without apologizing for simplicity. |

## Anti-pattern catalog

| Anti-pattern | Harm to the learner | Corrective action |
|---|---|---|
| **Lecturing instead of doing** | Substitutes passive reading for hands-on skill acquisition. | Replace prose lectures with concrete exercises that produce visible output. |
| **Over-explaining and abstracting** | Breaks "the magic spell of learning" and reverses the concrete-to-abstract learning direction. | Cut theory to a one-line concrete note and link to a `diataxis-explanation` page. |
| **Offering choices and options** | Forces beginners to weigh trade-offs they lack experience to judge. | Pick one default path and move alternatives to `diataxis-how-to` or `diataxis-reference`. |
| **Merging with a how-to guide** | Assumes prior competence and frames the lesson around messy production work. | Strip real-world edge cases, restore controlled setup, and center on learning outcomes. |
| **Presumptuous opening phrasing** | Writes `In this tutorial, you will learn ...`, promising an internal mental state instead of a concrete milestone. | Rewrite as `In this tutorial, we will create ...` naming the tangible deliverable. |
| **Omitting expected output and cues** | Leaves novices anxious about whether a silent command succeeded or failed. | Pair every step with exact expected output, a `Notice that ...` cue, and a recovery hint. |
| **Publishing untested steps** | One broken command shatters trust in the tutorial, the tutor, and the learner's own ability. | Execute the full lesson from scratch in a clean environment before publication. |
| **Exposing uncontrolled variables** | External network quirks, missing fixtures, or real-world variability derail a first encounter. | Control prerequisites, sample inputs, and starter files explicitly in advance. |

## Extended boundary matrix

### Action pair (tutorial vs. how-to guide)

Tutorials and how-to guides share the same practical, step-by-step surface form.
Because of that shared form, authors confuse and collapse them more often than any other pair in Diátaxis.
Separate them by user state and responsibility:

| Dimension | Tutorial (`diataxis-tutorial`) | How-to guide (`diataxis-how-to`) |
|---|---|---|
| **Axes and user state** | Action + Acquisition (learner at study) | Action + Application (practitioner at work) |
| **Orientation** | Learning-oriented (skills and confidence) | Goal-oriented (completing a real-world task) |
| **Prior competence** | Assumes a beginner with no prior mastery | Assumes basic competence with the tool |
| **Environment** | Contrived, controlled, predictable | Messy real-world production conditions |
| **Choices and branching** | One linear path with zero options | Accommodates flexibility, choices, and edge cases |
| **Primary responsibility** | Author bears responsibility for steps, safety, and success | User adapts the steps to their own real-world goal |

### Cross-axis boundaries (tutorial vs. explanation and reference)

- **Tutorial vs. Explanation (`diataxis-explanation`).**
  Both serve users at study (Acquisition), yet they occupy opposite sides of the Action/Cognition axis.
  Tutorials stay practical, concrete, and step-driven.
  Explanation stays theoretical, discursive, and wide-angle, exploring "why," history, and design trade-offs away from the keyboard.
  Link from tutorials to explanation pages rather than embedding theory inline.
- **Tutorial vs. Reference (`diataxis-reference`).**
  Tutorials and reference occupy diagonally opposite quadrants.
  Tutorials curate one linear learning narrative and deliberately ignore flags and alternatives.
  Reference delivers neutral, structured, complete technical descriptions of commands, schemas, and APIs for rapid lookup at work.
  Link from tutorials to reference pages for complete option catalogs.

## Official sources

- [Diátaxis tutorials](https://diataxis.fr/tutorials/)
- [The difference between a tutorial and a how-to guide](https://diataxis.fr/tutorials-how-to/)
