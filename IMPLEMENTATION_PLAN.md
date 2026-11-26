# Chronos implementation plan

## Product and licensing decision

Chronos is a web-first, project-planning application. Product code is written only in **Go, TypeScript, and JavaScript**. Python is reserved for future data-import, reporting, and test utilities.

### Target-language conversion rule

Any required upstream feature, API surface, file-format reader, calculation, or integration adapter implemented in another language is treated as a behavioural specification. Chronos will create an independently tested implementation in Go, TypeScript/JavaScript, or Python; it will not embed, transpile, or invoke C#, Java, Ruby, or other non-target-language application code. External services may be consumed over documented network protocols only through a product-owned Go or TypeScript adapter.

The selected upstream projects are valuable inputs but not a code-mixing strategy:

| Project | Intended use | Boundary |
| --- | --- | --- |
| Zametek.ProjectPlan | Scheduling behaviour, terminology, fixture ideas, and optional HTTP interoperability research | BSD-2-Clause; no C# source is incorporated because Chronos is Go/TypeScript-only. |
| ProjectLibre | Compatibility research for desktop-planning behaviours and import expectations | CPAL; reference only, no code copied. |
| OpenProject | Collaboration, portfolio, and workflow-product reference | GPLv3; reference/interoperability only, no code copied. |

## Target architecture

```text
Browser planner (TypeScript/JavaScript)
  |-- task sheet, Gantt timeline, filters, keyboard editing
  `-- JSON over HTTPS
          |
Go API
  |-- scheduling domain: dependencies, critical path, calendars, baselines
  |-- projects, resources, assignments, costs, audit records
  `-- PostgreSQL / object storage (phase 2)
          |
Python tooling (later)
  `-- validated CSV/XLSX import, exports, analytics and fixture generation
```

## Delivery phases

### 1. Scheduling MVP — in progress

- [x] Dependency-free Go scheduling domain.
- [x] FS, SS, FF, SF dependencies with lead/lag, cycle validation, early/late dates, float, and critical path.
- [x] JSON schedule API and browser planner with editable task grid and Gantt timeline.
- [x] Local browser persistence, WBS parent/child hierarchy, hierarchy-cycle validation, and milestones.
- [ ] Working-day calendars, constraints, summary-task roll-up, server persistence, and API contract tests.

### 2. Project-planning parity

- Projects, calendars, WBS, baseline snapshots, progress roll-up, resource sheet, assignments, capacity, costs, and earned value.
- CSV import/export first. Define a tested compatibility subset before any proprietary-format importer is promised.
- Printing/PDF reports and accessibility pass.

### 3. Collaboration and operations

- PostgreSQL persistence, organisations, roles, invitations, comments, attachments, audit trail, and conflict-safe updates.
- Authentication, backups, observability, rate limits, and container deployment.

### 4. Portfolio and integrations

- Cross-project health, capacity, financial roll-ups, and status reporting.
- Optional OpenProject-compatible export/import adapters only after a separate interoperability review.

## Definition of done for the current slice

1. A task network calculates deterministically and rejects invalid references/cycles.
2. A browser can edit task duration, progress, and predecessor relations, then see a recalculated critical path.
3. The implementation builds with the Go toolchain only and introduces no unreviewed external runtime dependency.
4. Added dependencies and any future upstream code usage are recorded in `LICENSES/THIRD_PARTY.md` before release.
5. Every completed capability is moved from the planned portion of `FEATURE_CATALOG.md` into its **Implemented features** section.
