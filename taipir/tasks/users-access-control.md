---
name: users-access-control
description: Design whether an access-control/permissions model is needed for User records
board: main
lane: backlog
tags: wayfinder:grilling
created-at: "2026-08-10"
created-by: seanmullen
assigned-to: seanmullen
parent: users-and-agents
---

## Question

Is any access-control/permissions model needed around who can create or edit User records? Taipir currently has no auth anywhere (docs/adr/0018 through 0023 all assume a single-operator, no-auth project) — does that mean this stays out of scope entirely, or is there a narrower concern here (e.g. accidentally overwriting an agent's system prompt) worth designing for even without real auth?
