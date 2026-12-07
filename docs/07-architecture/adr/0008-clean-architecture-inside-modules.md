# ADR-0008: Clean Architecture layers inside each module

- **Status:** Accepted
- **Date:** 04.12.2026

## Context

The supervisor asked to use Clean Architecture in the backend (supervisor feedback F8). [ADR-0002](0002-modular-monolith.md) already splits the backend into modules that own their tables and call each other only through public interfaces (NFR-MNT-01), but it does not say how the code inside a module is organised.

Two options were considered:

1. **Layers inside each module.** Every module has its own domain, use case and adapter layers.
2. **Common layers for the whole backend.** `internal/domain`, `internal/usecase` and `internal/adapter`, with the modules as sub-folders inside each layer.

| Criterion | Layers inside each module | Common layers |
|---|---|---|
| Module boundaries and table ownership (ADR-0002, NFR-MNT-01) | Kept: a module is one folder | A module is spread over three folders; boundaries are kept only by convention |
| Unit tests of business rules (NFR-MNT-03) | The domain layer of each module is tested without a database or HTTP | The same |
| Parallel work of two developers (D7) | Each member works mostly inside the folders of their own modules | One feature touches three shared folders |
| One transaction for a learning event (D1, ADR-0003) | Needs a transaction port shared by the modules | The same |
| Amount of structure | The same folders repeat in every module | One set of folders |

## Decision

Each module in `backend/internal/` follows Clean Architecture inside its own folder:

```
backend/internal/<module>/
├── <module>.go        public API: interfaces and types for other modules, constructor
└── internal/
    ├── domain/        entities, value objects and business rules
    ├── usecase/       use cases and the ports they need
    └── adapter/
        ├── http/      REST handlers
        ├── postgres/  repositories
        └── <module>/  client of another module's public API, when needed
```

1. **Dependencies point inwards.** `domain` imports only the Go standard library. `usecase` imports `domain` and defines ports: interfaces for repositories, other modules and transactions. `adapter` implements the ports and may import `platform` packages and the public API of other modules.
2. **Module boundaries are checked by the compiler.** The layers are inside the module's own `internal/` folder, so Go does not allow other modules or programs to import them. Other code uses only the module's root package (NFR-MNT-01).
3. **Calls between modules go through ports.** A use case that needs another module (for example, `learning` needs `gamification`) declares a port in its `usecase` layer; an adapter implements the port by calling the other module's public API.
4. **One transaction across modules (ADR-0003).** Use cases start a transaction through a transaction port implemented in `platform/database`. The transaction is passed in the request context, so the repositories of `learning`, `gamification`, `certificate` and `notification` write in the same transaction.
5. **Composition root.** `cmd/api` and `cmd/worker` create the modules and connect their ports; no module creates another module.
6. **`platform` stays outside the modules.** Its packages (`httpserver`, `database`, `queue`, `storage`, `mailer`, `config`) are the frameworks and drivers used by adapters and by the composition root.
7. **Gamification is one module.** `xp`, `level`, `streak`, `achievement` and `leaderboard` are packages of its domain layer.

## Consequences

- Business rules, above all the gamification rules, are unit-tested without a database or HTTP (NFR-MNT-03).
- ADR-0002 and ADR-0003 stay valid: this ADR describes the inside of a module, not the split into modules.
- Every module gets more folders and some mapping code between layers. A module with little logic (for example, `review`) keeps its use cases thin.
- Section 6 of the architecture description, the component diagram and the folders in `backend/internal/` follow this structure; the backend skeleton (DIP-27) is built on it.
