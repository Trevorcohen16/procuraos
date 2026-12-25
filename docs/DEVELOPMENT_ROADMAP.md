# ProcuraOS — Master Development Roadmap

**Product:** Open-core procurement and supplier management platform  
**Repository:** `Trevorcohen16/procuraos`  
**Current phase:** Phase 8 supplier management, Phase 9 purchase requests and Phase 17 workspace onboarding are in progress; the dashboard supports authenticated organization creation, supplier records and requester-owned purchase-request cancellation.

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
| 5 | Authentication: OIDC login, callback, verified identity and secure sessions | ✅ Implemented and CI-verified — OIDC discovery, authorization-code login/callback with state + nonce + PKCE, verified ID-token checks, issuer/subject provisioning, hashed sessions, session lookup middleware, logout and redirect validation pass CI; production provider setup remains |
| 6 | Organization selection, invitations, membership lifecycle, branches and departments | 🟡 In progress — invitation schema and least-privilege grants, invitation workflows, membership listing and updates, and verified organization access are implemented. The authenticated dashboard now supports organization selection and first-workspace creation; invitation email delivery and branch/department operations remain |
| 7 | RBAC and server-side authorization policies | 🟡 In progress — baseline role-permission map and authenticated organization permission middleware are implemented and CI-verified for membership and invitation routes; supplier routes now use the same enforcement. Broader endpoint coverage and policy integration tests remain |
| 8 | Supplier profiles, contacts, documents and verification | 🟡 In progress — supplier/contact lifecycle and separation-of-duties checks are implemented. The web workspace now opens supplier profiles, displays supplier details, supports contact create/edit/delete and primary-contact assignment, and lists document metadata with role-gated verify/reject actions. Document files remain private; upload/download is intentionally unavailable until a storage provider is configured. Migration `000008`, tenant-scoped document metadata, transactional audit events, least-privilege verification grants, provider-neutral ObjectStore interface, server-generated 192-bit keys and strict namespace validation are implemented. Provider adapter, upload/download orchestration and safe deletion remain. |
| 9 | Purchase requests, line items, attachments and lifecycle | 🟡 Draft/submission and requester-owned cancellation implemented — tenant-scoped request and line-item tables, RLS, restricted runtime grants, create/list/submit/cancel API, transactional audit events, row-locked cancellation, and responsive workspace UI are in place. Cancellation is exposed only to the requester in the dashboard; CI passed for the UI changes on commit `abb6a3e` (run #51516948223). The current form still creates one line item at a time; request attachments, multi-line editing and approval routing remain |
| 10 | Configurable approval workflows and delegation | ⬜ Planned |
| 11 | Budget allocations, commitments and concurrency-safe controls | ⬜ Planned |
| 12 | RFQs, quotations, evaluation and award decisions | ⬜ Planned |
| 13 | Purchase orders and order lifecycle | ⬜ Planned |
| 14 | Receiving, invoice matching and procurement close-out | ⬜ Planned |
| 15 | Audit history, outbox processing and notifications | 🟡 Basic organization-created audit event exists |
| 16 | Procurement dashboards, search, exports and reporting | ⬜ Planned |
| 17 | Complete responsive web application and UX | 🟡 `/dashboard` checks the server-side session, lists memberships, supports organization selection, creates a new organization through an authenticated API endpoint, loads live tenant-scoped supplier records and creates suppliers through the Go API. The onboarding endpoint derives the owner identity from the verified session, validates JSON input and creates the organization, owner membership and audit event atomically. Same-origin Next.js rewrites proxy `/auth`, `/organizations` and `/invitations` to the private API. OIDC provider and deployment environment configuration still required; supplier detail/contact UI is now implemented; secure document upload/download and complete workspace navigation remain |
| 18 | Public API, OpenAPI, webhooks and integration framework | ⬜ Planned |
| 19 | Community packaging, Docker deployment, backups and documentation | ⬜ Planned |
| 20 | Paid Business/Enterprise modules, licensing, billing and administration | ⬜ Planned |
| 21 | Security review, performance testing, release candidate and production launch | ⬜ Planned |

### What is already in the repository

- Go API foundation with health and readiness endpoints.
- Next.js + TypeScript application shell.
- PostgreSQL identity and organization migrations, plus OIDC issuer/subject identity mapping, revocable hashed-session schema, restricted verified-identity lookup and hash-only session resolution policies; database permissions allow session revocation only, not general session mutation.
- Row-level security policies and restricted runtime database role.
- SQLC configuration and CI generation.
- Tenant transaction helper that installs transaction-local user and organization context.
- Organization creation that atomically creates the organization, initial owner membership, and audit event.
- Organization listing for a verified user.
- Unit and PostgreSQL integration tests; the CI pipeline has verified the identity/authentication foundation and the ordered invitation migration plus least-privilege runtime grants. Invitation creation, acceptance, listing and revocation services are implemented. Authenticated membership role/status updates include serialized owner-count checks and audit recording. Supplier create/list/update and full contact create/list/update/delete services and endpoints are implemented with verified tenant access, role enforcement, validation and transactional audit records. Migration 000007 adds tenant-scoped contacts with a composite supplier/organization foreign key and a unique-primary-contact constraint. Migration 000008 adds supplier document metadata with private object keys, content hashes, expiry dates and verification state. The document service supports tenant-scoped metadata registration/listing and checks the live membership role before verification/rejection; audit events are written in the same transaction. CI passed for migration 000008, restricted runtime grants, backend tests, SQLC generation, frontend typecheck and build on commit `4183c44`. Object-storage adapter, upload/download handling and safe deletion lifecycle remain; API endpoint and document integration test commits are awaiting CI.
- Product, database, architecture, and ADR documentation.

### Current status / verification gate

The latest verified CI run for the current dashboard cancellation implementation passed on commit `abb6a3e` (run #51516948223): backend tests and frontend typecheck/build both succeeded. The cancellation control is displayed only for the original requester, while the API independently enforces ownership, active organization membership and legal lifecycle transitions; the database row lock serializes cancellation against submission and the audit event is committed in the same transaction. The first cancellation UI commit (`d0fa655`) failed CI, and its follow-up ownership and styling commits passed; the final state is verified by run #51516948223. Supplier document metadata, verification and key-validation foundations are implemented, but the `ObjectStore` is currently an interface only: no concrete provider adapter or upload/download orchestration exists. Do not claim file upload/download is available. Next: implement and test a private storage adapter with streaming size enforcement, server-computed SHA-256, tenant-scoped opaque keys, cleanup on metadata-registration failure and authorized retrieval; then add supplier document API lifecycle integration tests. In Phase 9, build request attachment metadata and secure file lifecycle only after the storage boundary is operational, then add multi-line editing and approval routing. Keep Phase 8 and Phase 9 in progress until their respective acceptance tests pass.

Phase 6 has started with migration `000006_organization_invitations`. Invitation records store only SHA-256 token hashes, constrain inviteable roles (no owner role), track expiry/acceptance/revocation, and expose token-based lookup through a dedicated transaction-local RLS setting. Runtime grants permit invitation creation and updates only to acceptance/revocation columns. The service-layer workflows create invitations only for active owners/admins and accept them only for a signed-in account with a verified matching email; invitation claim, membership creation and audit event share one transaction. Authenticated HTTP endpoints now expose invite creation and acceptance. The invite-creation endpoint returns the one-time token only to the authenticated inviter, with no-store cache headers; this is a temporary integration boundary until an email delivery adapter is configured. Basic input validation tests have been added. Invitation listing is capped at 100 recent records and returns status metadata only; revocation locks the pending invitation, changes only its revocation timestamp and writes an audit event in the same transaction. Latest membership administration CI is pending. Next: verify the supplier-contact CRUD CI run, add supplier create/list/update integration coverage, then close Phase 8 and begin purchase requests. Organization selection and branch/department operations plus email delivery remain Phase 6 follow-ups. Do not expose tenant routes until organization membership is verified server-side and the tenant context is installed from that verified membership.

