# SerpinEdu — Development of a Management System of Educational Electronic Courses

SerpinEdu is a web-based open marketplace of educational electronic courses. It supports the full course lifecycle — from course creation and moderation to learning and certification — and uses gamification (experience points, levels, daily streaks, achievements and leaderboards) to make learning more engaging.

Diploma project, Software Engineering, Astana IT University.

## Problem statement

Many learners start online courses but abandon them before completion, often because the learning process does not keep them interested. Popular course platforms such as Coursera and Udemy present learning mostly as a sequence of videos and tests, which the team perceives as monotonous and not engaging enough.

The project proposes an open course marketplace where authors publish courses and learners study them, extended with gamification mechanics (experience points, levels, daily streaks, achievements and leaderboards). The underlying hypothesis is that gamification makes the learning process more interesting and motivates learners to continue their courses.

The hypotheses and their current status are described in the [project proposal](docs/01-proposal/project-proposal.md) and the [evidence summary](docs/02-relevance-evidence/evidence-summary.md).

## Target users

| Role | Description |
|---|---|
| Guest | Unregistered visitor who browses the course catalogue |
| Student | Registered user who enrols in courses and studies them |
| Author | User who creates and publishes courses |
| Administrator | Platform operator who moderates content and manages the platform |

## Expected outcomes

- A working web application with a backend written in Go.
- User interface in English and Russian.
- A gamification subsystem in which new achievements can be added through the database without changing the code.
- Project documentation: requirements, architecture and diagrams, test plan and evaluation results.

## Team

| Member | GitHub | Role | Responsibilities |
|---|---|---|---|
| Yerassyl Kuanyshov | `yerassylkm` | Frontend developer, architect | Frontend (React + Next.js); authentication and authorization API; API testing; system architecture and diagrams |
| Adil Ramazan | `Adiilkwz` | Backend developer | Database (PostgreSQL); backend development (Go) |

**Supervisor:** Khaimuldin Askar

Details: [team and responsibilities](docs/10-project-management/team-and-responsibilities.md).

## Scope

**In scope**

- **Users and access:** registration, login, email confirmation, password recovery; roles guest, student, author and administrator; user profile.
- **Catalogue:** home page with course collections; search and filters by category, level, price, rating and language; course page with syllabus, author, reviews and a preview lesson.
- **For authors:** course builder (course → modules → lessons: video, text, test); tests with passing score and number of attempts; submitting a course for moderation; author dashboard with students, test question statistics, income and answers to questions.
- **Learning:** enrolment in free courses and payment for paid courses in test mode (simulated payments in USD); lesson page with the embedded YouTube or Vimeo player and course progress; questions on lessons; reviews with ratings; PDF certificate; student dashboard.
- **Administration:** course moderation, author applications, reports about content, categories, achievements, platform settings (commission, time zone of the weekly leaderboard).
- **Notifications:** email and in-app notifications.
- **Gamification:** experience points, levels, daily streaks in the student's time zone, achievements stored in the database, weekly and all-time leaderboards.

**Optional:** responsive layout for mobile browsers.

**Out of scope:** native mobile applications; real payment processing.

The full scope is in section 7 of the [project proposal](docs/01-proposal/project-proposal.md).

## Current status

**Prob-Period-1, approbation period (24.10.2026):** analysis, requirements, architecture, prototype and verification plan are completed. The application is not implemented yet. The milestones are described in [milestones](docs/10-project-management/milestones.md).

## Technologies

| Area | Technology | Decision |
|---|---|---|
| Backend | Go, modular monolith | [Technology comparison](docs/05-technology-comparison/technology-comparison.md), [ADR-0002](docs/07-architecture/adr/0002-modular-monolith.md) |
| Database | PostgreSQL | [Technology comparison](docs/05-technology-comparison/technology-comparison.md) |
| Frontend | React, Next.js, TypeScript | [Technology comparison](docs/05-technology-comparison/technology-comparison.md) |
| Frontend–backend interaction | REST API described with OpenAPI | [Technology comparison](docs/05-technology-comparison/technology-comparison.md) |
| Lesson videos | YouTube or Vimeo (embedded player) | [ADR-0004](docs/07-architecture/adr/0004-lesson-videos-on-youtube-or-vimeo.md) |
| File storage | RustFS (S3-compatible) | [ADR-0005](docs/07-architecture/adr/0005-object-storage-for-files.md), [ADR-0010](docs/07-architecture/adr/0010-rustfs-for-object-storage.md) |
| Background jobs | Worker with a job table in PostgreSQL | [ADR-0006](docs/07-architecture/adr/0006-background-jobs-in-postgresql.md) |

## Links

**YouTrack project:** https://dp-project.youtrack.cloud/agiles/204-1/current

**Documentation**

| # | Document | Location |
|---|---|---|
| 1 | Project proposal | [docs/01-proposal](docs/01-proposal/project-proposal.md) |
| 2 | Evidence of relevance (user interviews) | [docs/02-relevance-evidence](docs/02-relevance-evidence/evidence-summary.md) |
| 3 | Literature review | [docs/03-literature-review](docs/03-literature-review/literature-review.md) |
| 4 | Existing systems comparison | [docs/04-existing-systems-comparison](docs/04-existing-systems-comparison/existing-systems-comparison.md) |
| 5 | Technology comparison | [docs/05-technology-comparison](docs/05-technology-comparison/technology-comparison.md) |
| 6 | Requirements and acceptance criteria | [docs/06-requirements](docs/06-requirements/functional-requirements.md) |
| 7 | Architecture description and decisions | [docs/07-architecture](docs/07-architecture/architecture-description.md) |
| 8 | Diagrams (PlantUML sources and PNG exports) | [diagrams](diagrams/src/) |
| 9 | Prototype and API examples | [docs/08-prototype](docs/08-prototype/prototype.md) |
| 10 | Verification and evaluation plan | [docs/09-verification-plan](docs/09-verification-plan/verification-and-evaluation-plan.md) |
| 11 | Team, milestones, risks and dependencies | [docs/10-project-management](docs/10-project-management/milestones.md) |
| 12 | Supervisor feedback | [docs/11-supervisor-feedback](docs/11-supervisor-feedback/supervisor-feedback-log.md) |
| 13 | Pre-defense submissions | [docs/pre-defense](docs/pre-defense/) |
| 14 | Use of AI tools | [docs/ai-usage.md](docs/ai-usage.md) |

## Repository structure

```
.
├── backend/                 Go backend
│   ├── cmd/                 programs: api, worker
│   ├── internal/            modules (auth, catalog, course, gamification, …), each with domain, usecase and adapter layers (ADR-0008), and platform code
│   ├── migrations/          database migrations
│   ├── api/openapi.yaml     REST API specification
│   └── tests/integration/   integration tests
├── frontend/                Next.js web application
├── diagrams/
│   ├── src/                 PlantUML sources
│   └── exports/             PNG exports
├── docs/                    project documentation (01–11) and pre-defense summaries
├── tests/                   end-to-end tests, load tests, test data
├── .github/                 pull request template and CI workflow
├── docker-compose.yml       local environment (Docker Compose)
├── .env.example             configuration example with placeholder values
└── CONTRIBUTING.md          contribution rules
```

## How we work

Every work item is a YouTrack task (`DIP-<number>`). Each task is developed in its own branch named after the task ID, committed with the task ID as a prefix and merged into `main` through a pull request that the other team member reviews. Pull requests are merged with squash merge. Details are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Setup, run and test

### Run locally with Docker Compose

The whole system starts with one command ([`docker-compose.yml`](docker-compose.yml), NFR-POR-01, NFR-POR-02). Docker builds the API, the worker and the web application from the source code, so Go and Node.js are not needed for this.

Requirements: Git and Docker with Docker Compose v2 (Docker Desktop on Windows and macOS).

From the repository root:

```
cp .env.example .env
docker compose up --build
```

In Windows PowerShell the first command is `Copy-Item .env.example .env`. The placeholder values of `.env.example` work for local development; `.env` is never committed. The first start downloads the images and builds the application, which takes several minutes.

The services start in this order: PostgreSQL; `migrate`, which applies the migrations from `backend/migrations/` and exits; `api` and `worker`; `web` after the health check of the API passes.

| Service | Address on this computer | What it is |
|---|---|---|
| `web` | http://localhost:3000 | Web application (Next.js) |
| `api` | http://localhost:8080 (health check: http://localhost:8080/api/v1/health) | API application |
| `worker` | — | Background jobs ([ADR-0006](docs/07-architecture/adr/0006-background-jobs-in-postgresql.md)), for example the confirmation email after a registration |
| `postgres` | `localhost:5432` (`POSTGRES_PORT`) | PostgreSQL 18; the user, password and database are taken from `.env` |
| `migrate` | — | Applies the migrations once and exits with code 0 |
| `storage` | http://localhost:9000 (S3 API), http://localhost:9001 (console) | RustFS, S3-compatible object storage ([ADR-0010](docs/07-architecture/adr/0010-rustfs-for-object-storage.md)); the console login is `S3_ACCESS_KEY` and `S3_SECRET_KEY` |
| `mailpit` | http://localhost:8025 (inbox), `localhost:1025` (SMTP) | Mailpit, which catches all outgoing email |

The ports are published on all network interfaces of the computer, and `.env.example` contains placeholder passwords, so run the system only on a trusted network.

| Command | What it does |
|---|---|
| `docker compose up --build` | Builds the images and starts all services; Ctrl+C stops them |
| `docker compose up --build --detach` | The same in the background |
| `docker compose ps --all` | Shows the services and their state; `migrate` shows `Exited (0)` |
| `docker compose logs --follow api` | Shows the log of one service |
| `docker compose exec postgres psql -U serpinedu -d serpinedu` | Opens `psql` in the database (the user and the database from `.env`) |
| `docker compose down` | Stops and removes the containers; the data is kept |
| `docker compose down --volumes` | Also deletes the data (database and files); the next start creates an empty database and applies the migrations again |

`docker compose up` applies new migrations itself. To roll back the last migration without installing the migration tool, use the values of `POSTGRES_USER`, `POSTGRES_PASSWORD` and `POSTGRES_DB` from `.env`:

```
docker compose run --rm migrate -path=/migrations -database "postgres://serpinedu:change_me@postgres:5432/serpinedu?sslmode=disable" down 1
```

To work on one part of the system on this computer, start only the other services, for example:

- web application: `docker compose up --build api worker storage mailpit`, then `npm run dev` in `frontend/` (see below); requests to `/api/v1` go to the API at http://localhost:8080;
- backend: `docker compose up postgres migrate storage mailpit`, then `make run` and `make run-worker`; they connect to the database on `POSTGRES_PORT`.

If a start fails:

- `required variable ... is missing a value` or `env file ... not found`: `.env` is missing; copy `.env.example` to `.env`.
- `port is already allocated` or `Only one usage of each socket address`: another program uses the port. For PostgreSQL, set another `POSTGRES_PORT` in `.env`, for example `5433`; for the other ports, stop the program that uses them.
- After a change of `POSTGRES_USER`, `POSTGRES_PASSWORD` or `POSTGRES_DB` in `.env`, the existing database keeps the old values; run `docker compose down --volumes` to create it again.

### Web application (`frontend/`)

Requirements: Node.js 20.9 or later (an LTS version is recommended).

```
cd frontend
npm ci
npm run dev
```

The application opens at http://localhost:3000 and redirects to `/en` or `/ru` by the language of the browser. Requests to `/api/v1` are forwarded to the API application at `API_URL` (default `http://localhost:8080`, see [`.env.example`](.env.example)); another address can be set in `frontend/.env.local` before `npm run dev` or `npm run build`.

| Command | What it does |
|---|---|
| `npm run dev` | Starts the development server |
| `npm run build` | Builds the application for production |
| `npm run start` | Starts the built application |
| `npm run lint` | Checks the code with ESLint |
| `npm run typecheck` | Checks the TypeScript types |
| `npm run check:messages` | Checks that `messages/en.json` and `messages/ru.json` contain the same texts |
| `npm run api:types` | Generates `src/api/schema.d.ts` from `backend/api/openapi.yaml`; run it after every change of the API contract |

All interface texts are in `frontend/messages/en.json` and `frontend/messages/ru.json`; a new text is added to both files.

### Database migrations (`backend/migrations/`)

The database schema is created by versioned SQL migrations in the format of [golang-migrate](https://github.com/golang-migrate/migrate): each migration is a pair of files `000001_<name>.up.sql` (apply) and `000001_<name>.down.sql` (roll back). They follow the ER diagram ([`er.puml`](diagrams/src/er.puml)).

Install the migration tool once (requires Go):

```
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

The commands are run from the repository root and use the `POSTGRES_*` variables of `.env`; the database must be running.

| Command | What it does |
|---|---|
| `make migrate-up` | Applies all new migrations |
| `make migrate-down` | Rolls back the last migration |
| `make migrate-down-all` | Rolls back all migrations; the database becomes empty |
| `make migrate-create name=<name>` | Creates an empty pair of migration files with the next number |

### Backend tests

`make test` from the repository root (or `go test ./...` in `backend/`) runs all backend tests. Tests that need PostgreSQL (transactions, repositories, API tests with `httptest`) run only when the variable `TEST_DATABASE_URL` is set; otherwise they are skipped. Each of these tests creates its own empty database, applies all migrations from `backend/migrations/` and drops the database at the end, so the tests never touch the data of Docker Compose.

To run them on this computer:

1. Start PostgreSQL: `docker compose up --detach postgres`.
2. In `.env`, set `TEST_DATABASE_URL` to the maintenance database `postgres` with the user and the password of `.env`, for example `postgres://serpinedu:change_me@localhost:5432/postgres?sslmode=disable` (use your `POSTGRES_PORT` if you changed it).
3. Run `make test`. Without `make`, set the variable in the terminal and run `go test ./...` in `backend/`; in PowerShell: `$env:TEST_DATABASE_URL = "postgres://..."`.

In CI the Backend check starts its own PostgreSQL 18, and a missing `TEST_DATABASE_URL` fails the tests there, so they are never skipped.

### API specification

The API specification [`backend/api/openapi.yaml`](backend/api/openapi.yaml) is checked with Redocly CLI (requires Node.js):

```
npx @redocly/cli lint backend/api/openapi.yaml
```

### Continuous integration

Every pull request to `main` and every push to `main` runs [`.github/workflows/ci.yml`](.github/workflows/ci.yml) in GitHub Actions. The results are shown in the pull request, and branch protection of `main` requires the Backend, Frontend and API contract checks to pass before merging.

| Check | What it runs |
|---|---|
| Backend | `make lint` (gofmt, go vet), `make test` with PostgreSQL 18 for the tests that need a database, `make build` |
| Frontend | `npm ci`, `npm run lint`, `npm run typecheck`, `npm run check:messages`, a check that `src/api/schema.d.ts` matches `openapi.yaml`, `npm run build` |
| API contract | Redocly CLI lint of `backend/api/openapi.yaml` |
| Docker Compose | Starts the whole system with `.env.example` as `.env` (`docker compose up --build`) and checks the API health endpoint, the migrations, the web home page, Mailpit, the object storage and that all services keep running |

The same checks can be run locally before pushing: the backend targets from the repository root (`make lint test build`; for the tests with PostgreSQL see [Backend tests](#backend-tests)), the frontend commands in `frontend/`, the Redocly command above, and the steps of [Run locally with Docker Compose](#run-locally-with-docker-compose). Without `make` (for example on Windows), the backend checks are `gofmt -l .`, `go vet ./...`, `go test ./...` and `go build ./...` in `backend/`.