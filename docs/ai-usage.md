# Use of AI Tools

**Project:** SerpinEdu — Development of a Management System of Educational Electronic Courses
**Task:** DIP-25

This document discloses every use of generative AI tools in the project, as required by section 3.2 of the university guidelines. The supervisor accepted limited use of AI tools for preparing the documentation (F7 in the [supervisor feedback log](11-supervisor-feedback/supervisor-feedback-log.md)).

Every new use is added to this file in the same pull request as its result (see [CONTRIBUTING.md](../CONTRIBUTING.md)).

## 1. Uses

| # | Tool and version | Purpose | Document or stage | Date | Used by | How the result was checked | What the team did itself |
|---|---|---|---|---|---|---|---|
| 1 | Claude, model Claude Opus 5.5 | Translating the interview notes from Russian into English; each interviewer translated the notes of their own interviews | User interviews (DIP-3): [`02-relevance-evidence/interviews/`](02-relevance-evidence/interviews/) | 22.10.2026 | Yerassyl Kuanyshov (interviews 01, 03), Adil Ramazan (interviews 02, 04, 05) | The English notes were compared with the original answers in Russian | Conducted the interviews and recorded the answers in Russian |
| 2 | Claude, model Claude Opus 5.5 | Creating the UI prototype (all screens) from the project description, with existing course platforms such as Coursera as examples | Prototype (DIP-10): [`08-prototype/`](08-prototype/prototype.md) | 22.10.2026 | Yerassyl Kuanyshov | Each screen was checked against the functional requirements; see the traceability table in [`prototype.md`](08-prototype/prototype.md), section 5 | Wrote the project description that the screens are based on and chose the example platforms |
| 3 | Claude, model Claude Opus 5.5 | Drawing the System Context, Use Case and Component diagrams from the project description | Diagrams (DIP-8): [`diagrams/`](../diagrams/src/) | 22.10.2026 | Yerassyl Kuanyshov | Checked against the requirements and architectural drivers; see [`architecture-description.md`](07-architecture/architecture-description.md), sections 2–4 and 6 (use case → requirement table in section 4) | Decided what each diagram includes and excludes |
| 4 | Claude, model Claude Opus 5.5 | Updating the Component diagram with the layers inside each module | Backend module structure (DIP-22): [`component.puml`](../diagrams/src/component.puml) | 04.12.2026 | Yerassyl Kuanyshov | The diagram was checked against [ADR-0008](07-architecture/adr/0008-clean-architecture-inside-modules.md) and section 6.1 of the [architecture description](07-architecture/architecture-description.md) | Decided the structure of the modules (ADR-0008) and what the diagram shows |
| 5 | Claude, model Claude Opus 5.5 | Drafting the ER diagram and the description of the data model | Data model (DIP-26): [`er.puml`](../diagrams/src/er.puml), section 7 of the [architecture description](07-architecture/architecture-description.md) | 08.12.2026 | Adil Ramazan | Every table and column was checked against the functional and non-functional requirements and the rules of section 7 of the architecture description | Decided which tables are included, who owns the job table, how settings, roles and texts in two languages are stored |

## 2. Where AI tools were not used

The analysis and the documentation were written by the team without AI tools: project proposal, literature review, existing systems comparison, technology comparison, requirements, architecture description and ADRs (except the data model in section 7, use 5), verification and evaluation plan, project management documents and README.
