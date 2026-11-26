# Chronos

Chronos is a clean-room, web-first project planner built with Go and JavaScript. It is designed to grow toward Microsoft Project-style scheduling while keeping clear licence boundaries around the upstream projects that informed its roadmap.

## What works now

- Editable task sheet: task name, duration, progress, and dependency expressions.
- Dependency types: finish-to-start, start-to-start, finish-to-finish, start-to-finish; each supports lead/lag.
- Cycle and unknown-task validation.
- Local browser plan persistence, WBS indent/outdent, and zero-duration milestones.
- Forward/backward scheduling, float calculation, and critical-path highlighting.
- Local Go API and browser Gantt view with no external runtime dependencies.

## Run locally

```powershell
go test ./services/scheduler
go run ./apps/api
```

Then open [http://localhost:8080](http://localhost:8080). In the predecessor field, use comma-separated expressions such as `design:FS+0` or `brief:SS+2`.

## Repository layout

- `apps/api` — Go HTTP API and static-app host.
- `apps/web` — browser planner UI.
- `services/scheduler` — dependency-free scheduling engine and tests.
- `IMPLEMENTATION_PLAN.md` — scope, phases, architecture, and licence boundaries.
- `LICENSES/THIRD_PARTY.md` — provenance and licence inventory.

## Upstream boundaries

Zametek.ProjectPlan is BSD-2-Clause and informs scheduling research. ProjectLibre (CPAL) and OpenProject (GPLv3) are functional/interoperability references only. No source code from these projects is presently included in Chronos.
