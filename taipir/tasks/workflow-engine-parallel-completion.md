---
name: workflow-engine-parallel-completion
description: Implement full parallel state completion tracking — detect when all sub-regions are in final states and auto-fire ALL_DONE or ANY_REJECT events.
lane: backlog
tags: statecharts, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- When a task is in a parallel state, the machine must track the state of every sub-region (e.g. `review.code-review` and `review.qa`).
- When all sub-regions reach a final sub-state, automatically synthesize and fire the `ALL_DONE` event on the parallel state.
- If any sub-region reaches a rejected/failed final state, fire `ANY_REJECT` instead.
- Persist compound state paths (e.g. `review.code-review.approved+qa.passed`) in task frontmatter or a side-car structure.
