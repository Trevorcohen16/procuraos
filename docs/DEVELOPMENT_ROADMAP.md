# ProcuraOS — Master Development Roadmap

**Product:** Open-core procurement and supplier management platform  
**Repository:** `Trevorcohen16/procuraos`  
**Current phase:** Authentication foundation — tenant and organization services are implemented and CI is green; OIDC identity/session schema and verified identity lookup policy are implemented; protocol handlers are next.

This is the source of truth for project progress. Update it after each meaningful milestone. Status describes implementation, not merely planned work.

## Product destination

Deliver a secure, deployable procurement platform that lets organizations manage the full purchasing lifecycle:

`purchase request → budget validation → approval → sourcing/quotation → purchase order → receipt and audit`

The product will have two editions:

- **ProcuraOS Community:** free, open-source, self-hostable core under the repository's MIT license.
- **ProcuraOS Business / Enterprise:** paid commercial offerings built on top of Community, with separately licensed premium modules, hosted options, advanced administration, integrations, and support.

The Community edition must remain independently useful. Tenant isolation, secure authentication, basic roles and permissions, core procurement workflows, and essential auditability are not paywalled. See [OPEN_CORE_STRATEGY.md](OPEN_CORE_STRATEGY.md).

## Master roadmap and current status

| Phase | Milestone | Status |
|---|---|---|
| 0 | Product discovery, requirements, architecture and ADRs | ✅ Complete |
| 1 | Repository, developer tooling, Go API, Next.js shell, Docker and CI foundation | ✅ Implemented |
| 2 | PostgreSQL identity schema, tenant isolation, RLS and SQLC foundation | ✅ Implemented |
| 3 | Safe tenant transaction helper and cross-tenant tests | ✅ Implemented and CI-verified |
| 4 | Organization creation, initial owner membership, audit event and organization listing | ✅ Implemented and CI-verified |
| 5 | Authentication: OIDC login, callback, verified identity and secure sessions | 🟡 In progress — OIDC identity mapping, hashed sessions and verified identity lookup schema implemented; login/callback handlers next |
| 6 | Organization selection, invitations, membership lifecycle, branches and departments | 🟡 Partially started |
| 7 | RBAC and server-side authorization policies | ⬜ Planned |
| 8 | Supplier profiles, contacts, documents and verification | ⬜ Planned |
| 9 | Purchase requests, line items, attachments and lifecycle | ⬜ Planned |
| 10 | Configurable approval workflows and delegation | ⬜ Planned |
| 11 | Budget allocations, commitments and concurrency-safe controls | ⬜ Planned |
| 12 | RFQs, quotations, evaluation and award decisions | ⬜ Planned |
| 13 | Purchase orders and order lifecycle | ⬜ Planned |
| 14 | Receiving, invoice matching and procurement close-out | ⬜ Planned |
| 15 | Audit history, outbox processing and notifications | 🟡 Basic organization-created audit event exists |
| 16 | Procurement dashboards, search, exports and reporting | ⬜ Planned |
| 17 | Complete responsive web application and UX | 🟡 Initial Next.js shell exists |
| 18 | Public API, OpenAPI, webhooks and integration framework | ⬜ Planned |
| 19 | Community packaging, Docker deployment, backups and documentation | ⬜ Planned |
| 20 | Paid Business/Enterprise modules, licensing, billing and administration | ⬜ Planned |
| 21 | Security review, performance testing, release candidate and production launch | ⬜ Planned |

### What is already in the repository

- Go API foundation with health and readiness endpoints.
- Next.js + TypeScript application shell.
- PostgreSQL identity and organization migrations, plus OIDC issuer/subject identity mapping, revocable hashed-session schema and a restricted verified-identity lookup policy.
- Row-level security policies and restricted runtime database role.
- SQLC configuration and CI generation.
- Tenant transaction helper that installs transaction-local user and organization context.
- Organization creation that atomically creates the organization, initial owner membership, and audit event.
- Organization listing for a verified user.
- Unit and PostgreSQL integration tests; latest full CI run #70 passed, including all three ordered database migrations, restricted runtime-role grants, SQLC generation, Go formatting, backend tests, frontend typecheck and production build.
- Product, database, architecture, and ADR documentation.

### Current status / verification gate\n\nThe previous formatting failure was traced to `backend/internal/tenantdb/transaction_test.go` and fixed. **CI run #63 passed in full:** SQLC generation, Go formatting, backend unit/integration tests, frontend typecheck and production build. The authentication phase has started with migrations for stable OIDC issuer/subject identity mapping, hashed/revocable server-side sessions, and a restricted lookup policy for identities only after trusted token verification. The runtime database role now has only the required session-table grants. CI applies every ordered `*.up.sql` migration; **run #70 passed in full** after these changes.\n
