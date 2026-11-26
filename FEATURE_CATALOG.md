# Chronos feature catalogue

This catalogue lists the product capabilities Chronos can independently build using the three shared repositories as functional references:

- **Zametek.ProjectPlan (ZPP)** — desktop scheduling, scenario analysis, graphing, simulation, CLI/server behaviour.
- **ProjectLibre (PL)** — Microsoft Project-style planning, PERT, resource breakdown, and earned value.
- **OpenProject (OP)** — collaborative work, agile planning, portfolios, documentation, governance, and integrations.

**Implementation rule:** every entry is a clean-room Go, TypeScript/JavaScript, or Python implementation. It does not authorise copying, translating, embedding, or running upstream C#, Java, or Ruby code. See [UPSTREAM_INTEGRATION.md](docs/UPSTREAM_INTEGRATION.md) and [THIRD_PARTY.md](LICENSES/THIRD_PARTY.md).

## Implemented features

These capabilities are available in the current Chronos prototype. Every newly shipped feature must be moved here from the planned sections below.

| Area | Implemented capability | Current scope |
| --- | --- | --- |
| Task editing | Editable task spreadsheet | Name, duration, progress, and predecessor expressions. |
| Local plan storage | Browser persistence | The active plan saves to local browser storage; server-side projects are not implemented yet. |
| Work breakdown structure | Parent/child hierarchy | Select a task and use Indent/Outdent; parent references and hierarchy cycles are validated. Summary-date roll-up is still planned. |
| Milestones | Zero-duration milestone tasks | Select a task and use Milestone; it is scheduled as a zero-duration event. |
| Dependency scheduling | FS, SS, FF, SF links with lead/lag | Dependency expressions are editable and sent to the Go scheduling API. |
| Schedule validation | Dependency and hierarchy validation | Rejects unknown predecessors/parents, duplicate task IDs, negative durations, invalid progress, dependency cycles, and hierarchy cycles. |
| Critical-path analysis | Early/late dates, float, and critical flags | Go forward/backward-pass scheduler returns finish day and critical task IDs. |
| Gantt chart | Basic timeline rendering | Renders task bars and critical-path colouring from the calculated schedule. |
| Planner UI | ProjectLibre-inspired planner shell | Ribbon, view rail, task sheet, split Gantt pane, and status bar. |

## 1. Project scheduling and plans

| Feature | Description | Reference |
| --- | --- | --- |
| Project workspace | Create, open, duplicate, archive, and organise individual plans. | ZPP, PL, OP |
| Summary-task roll-up | Calculate summary start/finish, duration, progress, cost, and work from child tasks. | PL, OP |
| Extended task types | Summary tasks, deliverables, risks, features, bugs, and change requests. | PL, OP |
| Configurable task grid | Configurable columns, sort, filter, grouping, saved views, and bulk edits. | ZPP, OP |
| Durations and dates | Start/finish dates, working duration, deadline, manual/automatic scheduling. | ZPP, PL, OP |
| Constraints | ASAP/ALAP, start-no-earlier-than, finish-no-later-than, must-start/finish-on. | PL |
| Working calendars | Project, task, and resource calendars; work weeks, holidays, exceptions, time zones. | PL |
| Baselines | Save, compare, restore, and report planned versus current dates, duration, work, and cost. | OP |
| Extended progress tracking | Actual dates, remaining work, progress roll-up, and status date. | ZPP, PL |
| Scenarios | What-if schedule variants without changing the approved baseline. | ZPP |
| Recurring work | Repeating maintenance tasks, recurring milestones, and recurring meetings. | OP |
| Templates | Reusable project structures, calendars, task sets, workflows, reports, and meeting agendas. | OP |

## 2. Timeline, Gantt, and network views

| Feature | Description | Reference |
| --- | --- | --- |
| Advanced interactive Gantt | Task grid paired with progress, milestone diamonds, summary bars, and dependency arrows. | ZPP, PL, OP |
| Direct manipulation | Drag to move/resize bars, create links, edit labels, and preserve scheduling rules. | ZPP, OP |
| Timeline scale | Hour/day/week/month/quarter/year scale, zoom, auto-zoom, and focus/zen mode. | OP |
| Gantt configuration | Labels, colours, grouping, critical-path emphasis, filters, and saved public/private views. | ZPP, OP |
| Cross-project timeline | Show selected projects, subprojects, phases, and milestones in one filtered timeline. | OP |
| Network diagram | PERT/precedence graph with task nodes and dependency links. | ZPP, PL |
| WBS chart | Hierarchical work breakdown visualisation and export. | PL |
| Resource breakdown chart | Hierarchical resource/team visualisation. | PL |
| Charts and graphs | Progress, schedule, cost, workload, risk, and scenario charts. | ZPP, OP |
| Image/PDF exports | Print-ready Gantt, network, WBS, RBS, and dashboard exports. | ZPP, OP |

## 3. Estimation, risk, and simulation

| Feature | Description | Reference |
| --- | --- | --- |
| PERT estimates | Optimistic, most-likely, pessimistic durations and calculated expected duration. | ZPP, PL |
| Monte Carlo simulation | Probabilistic project completion forecasts based on PERT estimates. | ZPP |
| Simulation dashboard | Completion distribution, confidence levels, target finish-date probability, and simulation metrics. | ZPP |
| Risk register | Risk tasks/work packages, impact/likelihood, mitigation actions, owners, and dates. | OP |
| Schedule health | Late-task, constraint, critical-path, missing-assignment, and over-allocation warnings. | ZPP, PL, OP |

## 4. Resources, assignments, and capacity

| Feature | Description | Reference |
| --- | --- | --- |
| Resource sheet | People, roles, equipment, materials, cost resources, skills, and availability. | PL, OP |
| Task assignments | Assign one or more resources, units, work, allocation, role, and assignment dates. | PL, OP |
| Capacity planning | Availability, planned load, remaining capacity, and allocation across projects. | PL, OP |
| Resource levelling | Detect over-allocation and suggest/recalculate task sequencing within constraints. | PL |
| Team planner | Drag assignments across a timeline and inspect team workload. | OP |
| Resource histograms | Workload/capacity charts by person, role, project, or period. | PL |
| Multi-project resource pool | Shared resource catalogue and aggregate utilisation. | PL, OP |
| Placeholder resources | Plan demand before named people are assigned. | OP |

## 5. Financial planning and earned value

| Feature | Description | Reference |
| --- | --- | --- |
| Cost rates | Resource standard/overtime rates, material prices, fixed costs, and unit costs. | PL, OP |
| Budget management | Project budgets, planned/spent/remaining values, cost categories, and approvals. | OP |
| Cost reporting | Time, labour, material, and unit-cost reports with drill-down. | OP |
| Earned value | PV, EV, AC, CV, SV, CPI, SPI, EAC, ETC, VAC, and performance trends. | PL |
| Cash-flow view | Planned/actual costs and budget forecast by period. | PL, OP |

## 6. Agile, product, and release planning

| Feature | Description | Reference |
| --- | --- | --- |
| Kanban boards | Flexible columns, cards, WIP limits, drag/drop prioritisation, and card-level updates. | OP |
| Scrum backlogs | Product backlog, sprint backlog, taskboard, story estimation, sprint planning, and burndown. | OP |
| SAFe-style planning | Portfolio/program/team hierarchy, features, epics, releases, and roadmap alignment. | OP |
| Product roadmaps | Time-based product/release plans linked to work packages and milestones. | OP |
| Issue tracking | Tasks, bugs, features, risks, requests, custom states, priorities, and workflow rules. | OP |
| Release management | Versions/releases, target dates, scope, progress, and release notes. | OP |

## 7. Collaboration and knowledge management

| Feature | Description | Reference |
| --- | --- | --- |
| Multi-user projects | Organisations, projects/subprojects, members, roles, permissions, and invitations. | OP |
| Comments and mentions | Threaded discussion, @mentions, reactions, subscriptions, and notifications. | OP |
| Activity feed | Auditable history of task, schedule, document, and membership changes. | OP |
| Documents and attachments | Upload, version, link, search, preview, and permission-check project files. | OP |
| Wiki | Collaborative pages, revisions, links to work, and project-close knowledge capture. | OP |
| Forums and news | Project announcements and topic discussions. | OP |
| Meetings | One-time/recurring meetings, agenda, minutes, actions, participant tracking, and calendar feeds. | OP |
| Project dashboards | Configurable status widgets, progress, milestones, assigned work, costs, and recent activity. | OP |

## 8. Portfolio, governance, and reporting

| Feature | Description | Reference |
| --- | --- | --- |
| Portfolio hierarchy | Portfolios, programmes, projects, subprojects, and project collections. | OP |
| Portfolio dashboards | Health, schedule, capacity, budget, risk, and strategic roll-ups across projects. | OP |
| Project status | RAG health, custom fields, scorecards, status reports, and decision logs. | OP |
| Project initiation | Intake forms, review workflow, scoring, approval, and conversion into a project. | OP |
| Custom fields | Typed fields, formulas/calculated values, controlled lists, weighted scores, and validation. | OP |
| Workflows | Type/state transitions, required fields, role-based permissions, and automated notifications. | OP |
| Project lifecycle | Configurable stages, gates, archive/restore, and retention rules. | OP |
| Audit and compliance | Change history, exports, data retention, immutable audit events, and read-only mode. | OP |
| Report builder | Saved filters, tabular reports, scheduled exports, charts, and PDF/CSV/XLSX output. | ZPP, OP |

## 9. Data exchange, automation, and integrations

| Feature | Description | Reference |
| --- | --- | --- |
| Native plan format | Versioned Chronos plan document with migrations and integrity checks. | ZPP, PL |
| CSV/XLSX | Validated import/export with complete error reporting and dry-run previews. | ZPP, OP |
| External project import | Define and test a supported subset for Microsoft Project-compatible and ProjectLibre-style data. | PL |
| REST API | Versioned JSON API for projects, schedules, tasks, resources, time, cost, and collaboration. | ZPP, OP |
| CLI | Scriptable plan validation, scheduling, reporting, import/export, and automation jobs. | ZPP |
| Webhooks | Event delivery for task, schedule, comment, time, and project changes. | OP |
| Git integrations | Link commits, branches, pull requests, CI status, and issues to work items. | OP |
| Document storage | Nextcloud, OneDrive, SharePoint, XWiki, and generic file-storage connectors. | OP |
| Calendar feeds | iCalendar export/subscription for milestones, meetings, and assigned work. | OP |
| Identity integrations | OIDC, SAML, LDAP, SCIM, API tokens, and service accounts. | OP |
| Automation assistants | Searchable tool/API layer for safe agent or workflow automation. | OP |

## 10. Platform quality and administration

| Feature | Description | Reference |
| --- | --- | --- |
| Self-hosted deployment | Containerised Go API, database migrations, storage configuration, backups, and upgrades. | OP |
| Multi-tenancy | Organisation-level isolation, quotas, data export, and deletion controls. | OP |
| Security | RBAC, project permissions, audit logs, secure uploads, malware-scanning integration, rate limits, and session controls. | OP |
| Accessibility | Keyboard-first task editing, accessible Gantt controls, responsive layouts, and screen-reader support. | ZPP, OP |
| Localisation | Translation catalogue, date/number formats, time zones, and regional calendars. | ZPP, OP |
| Offline-first planning | Local drafts, conflict-aware sync, and a clear online/offline state. | ZPP |
| Reliability | Autosave, recoverable save failures, background jobs, retry policies, health checks, and observability. | ZPP, OP |

## Suggested delivery order

1. **Scheduling foundation:** calendars, WBS, milestones, constraints, persistence, Gantt editing, CSV import/export.
2. **Professional planning:** resources, capacity, baselines, costs, earned value, PERT, simulation, reports.
3. **Team collaboration:** accounts, permissions, comments, attachments, activity, dashboards, boards, time tracking.
4. **Portfolio and operations:** multi-project planning, portfolio health, governance, integrations, deployment, security.

The remaining entries are planned capabilities, not claims that Chronos already has them. See **Implemented features** for the current prototype scope.
