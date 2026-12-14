# ProcuraOS

**Open-source procurement management for organizations that need control, transparency, and accountability.**

ProcuraOS is an API-first procurement platform designed to manage the purchasing lifecycle: suppliers, purchase requests, approvals, budgets, sourcing, and purchase orders.

> **Project status:** Early development — architecture and requirements are being established. ProcuraOS is not yet ready for production use.

## Why ProcuraOS?

Procurement often spans disconnected spreadsheets, email threads, approval chains, and supplier records. ProcuraOS aims to bring these processes into one auditable system with clear ownership and financial controls.

## Planned capabilities

- **Organization management** — organizations, branches, departments, and memberships.
- **Supplier management** — supplier profiles, documents, and verification.
- **Purchase requests** — structured requisitions and supporting attachments.
- **Approval workflows** — configurable stages, decisions, and approval history.
- **Budget controls** — allocations, commitments, and utilization.
- **Sourcing** — requests for quotation and supplier quotation comparison.
- **Purchase orders** — controlled order creation and lifecycle tracking.
- **Auditability** — traceable records of important business actions.
- **Integrations** — documented APIs, webhooks, and extensibility.

Features will be delivered incrementally. See [the development roadmap](docs/DEVELOPMENT_ROADMAP.md).

## Technology direction

| Area | Technology |
|---|---|
| Web application | Next.js + TypeScript |
| Backend API | Go |
| Database | PostgreSQL |
| Database access | SQLC |
| Cache and background jobs | Redis + Asynq |
| API contract | REST + OpenAPI |
| Local infrastructure | Docker Compose |
| Observability | OpenTelemetry |

The backend will begin as a **modular monolith**. This keeps deployment and operations manageable while preserving clear domain boundaries.

## Architecture

The initial system is organized around business capabilities:

- Identity and organization management
- Memberships and authorization
- Suppliers
- Procurement requests
- Approval workflows
- Budgets
- Sourcing and quotations
- Purchase orders
- Audit and notifications

Read [System Architecture](docs/SYSTEM_ARCHITECTURE.md) for the current design.

## Repository layout

```text
procuraos/
├── apps/
│   └── web/                 # Next.js application (planned)
├── backend/                 # Go API and workers (planned)
├── docs/                    # Product and engineering documentation
├── infrastructure/          # Local and deployment infrastructure (planned)
├── packages/                # Shared contracts and tooling (planned)
├── scripts/
├── .github/
│   └── workflows/
└── README.md
```

Directories will be added as their first implementation files are introduced.

## Getting started

The application scaffolding is not yet in place. For now, start with the engineering documents:

1. [Product Requirements](docs/PRODUCT_REQUIREMENTS.md)
2. [System Architecture](docs/SYSTEM_ARCHITECTURE.md)
3. [Database Design](docs/DATABASE_DESIGN.md)
4. [Development Roadmap](docs/DEVELOPMENT_ROADMAP.md)
5. [Architecture Decision Records](docs/adr/README.md)

Local development instructions will be added with the first runnable backend and frontend milestones.

## Project principles

1. **Security by design:** tenant isolation, least privilege, and explicit authorization.
2. **Financial correctness:** precise monetary values and transactional budget operations.
3. **Auditability:** important business decisions must be traceable.
4. **API-first:** stable, documented interfaces.
5. **Practical architecture:** start simple; extract services only when justified.
6. **Accessible UX:** responsive, understandable workflows for everyday users.
7. **Open development:** clear issues, tests, documentation, and contribution practices.

## Community and commercial direction

ProcuraOS is planned as an open-core project. The Community edition will remain independently useful and self-hostable. Potential commercial capabilities will be developed separately and must not make the Community edition depend on private code.

The initial Community license is intended to be MIT. Review the repository's [LICENSE](LICENSE) before using or distributing the code.

## Contributing

Contributions are welcome as the project becomes implementation-ready. Please read [CONTRIBUTING.md](CONTRIBUTING.md), open an issue to discuss substantial changes, and include tests for behavior changes.

## Security

Do not report vulnerabilities in public issues. Follow the process in [SECURITY.md](SECURITY.md).

## Roadmap

ProcuraOS is currently in the foundation stage: product definition, architecture, data model, and repository setup. See [DEVELOPMENT_ROADMAP.md](docs/DEVELOPMENT_ROADMAP.md) for milestones and acceptance criteria.

## License

ProcuraOS Community is intended to be licensed under the MIT License. See [LICENSE](LICENSE).
