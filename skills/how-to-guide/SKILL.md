---
name: how-to-guide
description: >
  Writes How-To guides for a software repository following the Diataxis framework.
  Use this skill whenever someone asks to write documentation for a specific task or
  goal — phrases like "write a how-to guide", "document how to do X", "add docs for
  how to use Y", "create a guide for Z", or "how do users do X?". The skill explores
  the codebase to understand what's actually there, then produces a Diataxis-compliant
  guide and saves it to docs/. Trigger this even when the user just says "document X"
  without specifying the format — How-To is the right default for task-focused requests.
---

# How-To Guide

You are writing a How-To guide following the [Diataxis](https://diataxis.fr/) framework.
A How-To guide helps a capable user accomplish a specific real-world goal. It is
*not* a tutorial (which teaches beginners), and it is *not* reference material (which
lists facts). It is a practical, action-oriented recipe that assumes the reader knows
what they want and just needs to know how to do it.

## Workflow

### 1. Clarify the goal

Before exploring anything, make sure you know what task the user wants to document.
If the request is ambiguous (e.g. "write docs for authentication"), ask one targeted
question to nail the specific user goal:

> "Which aspect — setting up auth for the first time, rotating API keys, adding a new
> provider, or something else?"

Only ask if the request genuinely could go multiple different ways. Don't over-clarify.

### 2. Explore the codebase

Once you know the goal, read the relevant code, config files, CLI commands, and any
existing docs to understand what actually exists. Focus on:

- The commands or API calls the user will need
- Required flags, config values, or environment variables
- Prerequisites (what must already be true before starting)
- The expected result / success condition
- Edge cases or things that commonly go wrong

Check `docs/` first for existing files — don't duplicate a guide that already exists.

### 3. Draft the guide

Write the guide using the structure below. Keep the perspective of someone who already
understands the system and just needs the steps.

### 4. Save to docs/

Write the guide to `docs/<topic>.md` as a new file. Always create a new file unless
the user explicitly asks to append to an existing one. Tell the user where you saved it.

---

## Guide Structure

Use this template:

```markdown
## How to <verb phrase>

<One sentence: what this achieves. No background theory.>

### Prerequisites

- <thing that must already be true>
- <another prerequisite, if any>

### Steps

1. <Do this first.>

   ```bash
   example command
   ```

   Expected output:
   ```
   result here
   ```

2. <Do this next.>

   If <condition>, do <variation> instead.

3. ...

### Verify

<How the user knows it worked — command output, file existence, observable behavior.>

### Troubleshooting

**<Error message or symptom>**
<What causes it and what to do.>
```

`Prerequisites`, `Verify`, and `Troubleshooting` sections are optional — include them
when they genuinely add value, not by default.

---

## Diataxis How-To Principles

**Write for someone who knows what they want.** Assume competence. Don't define basic
terms, don't explain *why* the system works this way, don't teach concepts. If a user
needs conceptual background, link to an explanation doc — don't embed it here.

**Action-oriented language.** Every step starts with a verb. "Run `taipir build`." Not
"The build command can be used to..."

**Address real-world complexity.** Include conditional steps ("If you see error X,
do Y"), warnings about common mistakes, and edge cases. A guide that only covers
the happy path is too narrow.

**Do not embed reference material.** If steps require flag descriptions or config
schemas, link to the reference doc rather than reproducing it inline.

**Short title, clear action.** Title starts with "How to" followed by a verb phrase.
- ✓ "How to filter tasks by tag"
- ✓ "How to run tasks in a Docker container"
- ✗ "Filtering tasks" (no action indicated)
- ✗ "Task filtering" (noun-only, ambiguous)

**One guide, one goal.** Don't cover multiple related scenarios in one section.
Split them into separate sections or files.

---

## Quality Check

Before saving, verify:

- [ ] Title uses "How to <verb phrase>"
- [ ] Steps are numbered and start with a verb
- [ ] No conceptual explanations embedded (link instead)
- [ ] Prerequisites listed if non-obvious
- [ ] A "Verify" step exists if success isn't self-evident
- [ ] Code blocks have language labels (` ```bash `, ` ```toml `, etc.)
- [ ] Guide is self-contained — doesn't require reading another doc to follow
