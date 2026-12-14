# ProcuraOS — Master Development Roadmap

**Product:** Open-core procurement and supplier management platform  
**Repository:** `Trevorcohen16/procuraos`  
**Current phase:** Identity foundation — tenant and organization services implemented; authentication is next after CI is green.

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
| 3 | Safe tenant transaction helper and cross-tenant tests | ✅ Implemented; CI verification pending |
| 4 | Organization creation, initial owner membership, audit event and organization listing | ✅ Implemented; CI verification pending |
| 5 | Authentication: OIDC login, callback, verified identity and secure sessions | ⏭️ Next |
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
- PostgreSQL identity and organization migration.
- Row-level security policies and restricted runtime database role.
- SQLC configuration and CI generation.
- Tenant transaction helper that installs transaction-local user and organization context.
- Organization creation that atomically creates the organization, initial owner membership, and audit event.
- Organization listing for a verified user.
- Unit and PostgreSQL integration tests.
- Product, database, architecture, and ADR documentation.

### Current blocker / verification gate

The latest CI run (run #58, commit `1633189`) had a successful frontend typecheck/build and successful migration and SQLC generation. The backend job stopped at `gofmt`; tests were skipped. A formatting correction has now been committed. **The next action is to verify the new CI run and fix any remaining formatting or test failures before starting authentication.**

## Detailed delivery phases

### Phase A — Identity and access foundation
1. Complete CI and integration-test verification.
2. Implement provider-agnostic OpenID Connect with state, nonce, PKCE and verified ID tokens.
3. Create/update users from stable issuer + subject identity; do not identify accounts by unverified email alone.
4. Add server-side sessions, secure cookies, logout, expiry and session revocation.
5. Add organization selection and verify active membership on every tenant-scoped request.
6. Implement roles and permission checks in the backend.

**Exit criteria:** a user can securely sign in, belong to multiple organizations, select a workspace, and only access data allowed by their active membership and permissions.

### Phase B — Core procurement
1. Supplier management.
2. Purchase requests and supporting documents.
3. Approval rules and approval execution.
4. Budget allocation and commitments.
5. RFQs and quotation evaluation.
6. Purchase orders and receiving.

**Exit criteria:** an organization can complete a traceable request-to-order workflow without direct database intervention.

### Phase C — Operational readiness
1. Audit coverage for all critical actions.
2. Reliable outbox worker and notifications.
3. Reporting, search, filters and exports.
4. API documentation, webhooks and integrations.
5. Accessibility, performance, backup/restore and security testing.
6. Community deployment guides and demo environment.

**Exit criteria:** Community can be installed, configured, operated, upgraded and backed up by an independent organization.

### Phase D — Commercial editions
1. Identify premium capabilities that provide measurable additional value.
2. Implement a clean edition/feature boundary without weakening Community security.
3. Build paid administration, advanced workflows, enterprise integrations and support capabilities.
4. Add subscription/billing and entitlement enforcement only after product packaging is validated.
5. Publish transparent pricing, service limits, support terms and upgrade/migration documentation.

**Exit criteria:** customers can adopt Community for free or pay for clearly differentiated hosted and advanced capabilities without being forced to migrate to a different product.

### Phase E — Release and growth
1. Independent security review and threat-model closure.
2. Load, concurrency and recovery testing.
3. Release candidate and upgrade testing.
4. Publish documentation, demo, screenshots, roadmap and contribution guide.
5. Launch Community and commercial offerings.
6. Track adoption, issues, contributor activity and customer feedback.

## Engineering quality gates

Every milestone must include relevant:
- Unit, integration and end-to-end tests.
- Authorization and tenant-isolation tests.
- Database migration and rollback review.
- API contract and documentation updates.
- Formatting, linting, type checks and successful CI.
- Dependency, secret and vulnerability scanning.
- Accessibility and responsive UX review where applicable.
- Operational logging and failure visibility.

## Learning checkpoints

As we build, explain the relevant concepts and trade-offs: Go interfaces and packages, OIDC and sessions, PostgreSQL transactions and RLS, authorization design, SQLC, concurrency, workflow engines, financial correctness, API design, testing, CI/CD, and open-core product strategy.

## Immediate next action

Verify CI for the formatting-fix commit. If green, inspect the existing router, configuration, user schema and dependencies, then implement the authentication foundation in small tested increments. Do not expose organization creation or tenant APIs publicly until verified authentication and authorization are enforced.
