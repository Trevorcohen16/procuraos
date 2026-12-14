# System Architecture — ProcuraOS

**Status:** Initial architecture baseline  
**Architecture style:** Modular monolith  
**Primary backend:** Go  
**Web application:** Next.js + TypeScript

## 1. Architecture goals

- Keep the first deployment understandable and economical to operate.
- Enforce domain boundaries inside the codebase.
- Make organization isolation a foundational security property.
- Keep business rules independent from HTTP and persistence details.
- Support reliable background work and integrations.
- Preserve the option to extract services only when operational evidence justifies it.

## 2. System context

The web application communicates with a versioned Go REST API. The API coordinates domain modules and persists state in PostgreSQL. Redis supports background job processing and selected ephemeral coordination. Private object storage holds uploaded documents. Workers process outbox events and asynchronous tasks.

```text
Browser
  |
  v
Next.js Web App
  |
  v
Go REST API -------------------- OpenAPI contract
  |
  +---- Identity and Organizations
  +---- Memberships and Authorization
  +---- Suppliers
  +---- Procurement Requests
  +---- Approvals
  +---- Budgets
  +---- Sourcing
  +---- Purchase Orders
  +---- Audit
  +---- Notifications and Integrations
  |
  +---- PostgreSQL
  +---- Redis / Asynq
  +---- S3-compatible private object storage

Worker
  +---- Outbox dispatcher
  +---- Email and notification jobs
  +---- Webhook delivery
  +---- Document and report processing
```

## 3. Technology decisions

| Concern | Initial choice | Rationale |
|---|---|---|
| Web | Next.js + TypeScript | Mature React ecosystem and strong typing |
| UI | Tailwind CSS + shadcn/ui | Consistent, accessible component foundation |
| API | Go | Strong standard library, concurrency, simple deployment |
| API style | REST + OpenAPI | Interoperability and generated clients |
| Database | PostgreSQL | Transactions, relational integrity, RLS |
| SQL layer | SQLC | Explicit SQL with generated Go types |
| Migrations | golang-migrate | Versioned, reviewable schema changes |
| Cache/jobs | Redis + Asynq | Background processing and retries |
| Storage | S3-compatible | Private document storage |
| Tests | Go testing + Playwright | Unit, integration, and browser-level tests |
| Local environment | Docker Compose | Reproducible dependencies |
| Observability | OpenTelemetry | Vendor-neutral traces and metrics |

Specific library versions and compatibility will be selected and pinned during implementation.

## 4. Backend module boundaries

Each module should expose application-level interfaces rather than allowing other modules to depend on its internal implementation.

Suggested modules:

- `identity`: credentials, sessions, identity-provider integration.
- `organizations`: organization settings, branches, departments.
- `memberships`: invitations and organization membership lifecycle.
- `authorization`: permissions and policy evaluation.
- `suppliers`: supplier records, contacts, documents, verification.
- `procurement`: purchase requests and request items.
- `approvals`: workflow definitions, instances, actions.
- `budgets`: allocations, reservations, adjustments, utilization.
- `sourcing`: RFQs, supplier responses, evaluations.
- `purchaseorders`: orders, line items, lifecycle.
- `audit`: append-only business and security event records.
- `notifications`: in-app and email delivery.
- `integrations`: API credentials, webhooks, external adapters.

A module owns its invariants. Cross-module operations are coordinated through application services and explicit interfaces.

## 5. Request processing layers

```text
HTTP Router / Middleware
        |
Handler (transport DTOs)
        |
Application Service (use case)
        |
Domain Model / Business Rules
        |
Repository Interface
        |
PostgreSQL Adapter
```

Handlers handle transport concerns. Application services coordinate use cases and transactions. Domain logic enforces invariants. Repositories implement persistence interfaces. Do not put business rules in handlers or frontend code.

## 6. Multi-tenancy and isolation

Initial tenancy model: shared PostgreSQL database and shared schema, with an `organization_id` on organization-owned records.

Every request must establish:
1. Authenticated actor identity.
2. Explicit active organization.
3. Valid membership in that organization.
4. Permission to perform the action.
5. Resource ownership and state validity.

Database access must be tenant-scoped. PostgreSQL Row-Level Security is an additional defense, not a substitute for application authorization.

### RLS and connection pooling

- Set tenant context transaction-locally, for example with `SET LOCAL` or `set_config(..., true)`.
- Do not use persistent session-level tenant settings with pooled connections.
- Execute tenant-sensitive operations inside transactions with the context established first.
- Use a restricted application database role; do not run the application as a superuser or a role that bypasses RLS.
- Test pooled-connection reuse and cross-tenant access explicitly.
- Background jobs must carry an organization identifier and revalidate access and resource ownership.

Global records, such as identity-provider identities, require deliberate policies and must not accidentally inherit tenant assumptions.

## 7. Authorization model

Use RBAC for manageable role assignment, with contextual checks for resource ownership, organization, amount thresholds, workflow state, and separation of duties.

Examples:
- A requester cannot approve their own request when policy prohibits self-approval.
- An approver can act only on an assigned pending approval step.
- A user cannot read a supplier or purchase order from another organization.
- A purchase order cannot be issued before required approvals.

Authorization is enforced server-side for every operation.

## 8. API conventions

- Base path: `/api/v1`.
- JSON request and response bodies.
- Consistent error envelope with stable machine-readable codes.
- Cursor or limit/offset pagination, selected consistently per endpoint.
- Explicit filtering and sorting allowlists.
- Request IDs and correlation IDs in logs.
- Idempotency keys for operations where clients may retry safely.
- OpenAPI updated with every externally visible API change.

Example resource paths:

```text
POST   /api/v1/organizations
GET    /api/v1/organizations/{organizationID}/suppliers
POST   /api/v1/suppliers
POST   /api/v1/purchase-requests
POST   /api/v1/purchase-requests/{requestID}/submit
POST   /api/v1/approvals/{approvalID}/approve
POST   /api/v1/approvals/{approvalID}/reject
POST   /api/v1/purchase-orders
```

The active organization should be established through a documented, validated request context. Never trust an organization ID supplied by a client without checking membership and resource ownership.

## 9. Transactions and domain events

Use a transactional outbox for events that must not be lost.

Within one database transaction:
1. Validate and change domain state.
2. Persist the state change.
3. Insert an outbox event.
4. Commit.

A worker reads pending events, processes them, and records delivery state. Consumers must be idempotent because delivery is generally at-least-once, not exactly-once.

Do not send email or call external webhooks while holding a database transaction open.

## 10. Background jobs

Initial jobs:
- Outbox dispatch.
- Email delivery.
- In-app notification fan-out.
- Webhook delivery and retry.
- Document scanning and metadata extraction.
- Report generation.
- Approval reminders.

Jobs need bounded retries, backoff, dead-letter or terminal-failure visibility, idempotency, structured logs, and tenant context.

## 11. File handling

- Store files in private buckets.
- Use short-lived signed URLs after authorization.
- Validate file size, extension, and detected content type.
- Generate storage keys server-side.
- Scan untrusted files before making them available to other users.
- Store metadata and ownership in PostgreSQL.
- Never expose permanent public URLs for confidential procurement documents.

## 12. Deployment

Start with Docker Compose for local development. Production can use a managed PostgreSQL service, managed or dedicated Redis, private object storage, and separately deployed API and worker processes from the same codebase.

Kubernetes is not required for the initial product. Add it only when operational scale and team needs justify its complexity.

## 13. Observability and reliability

- Structured JSON logs.
- Request and correlation IDs.
- OpenTelemetry traces.
- Metrics for latency, errors, job queues, and database health.
- Liveness and readiness endpoints.
- Database backup and restore drills.
- Dependency and container vulnerability scanning.
- Alerts for failed background jobs and unusual error rates.

## 14. Architecture evolution

Keep module boundaries and contracts stable. Extract a module into a service only when there is a demonstrated need for independent scaling, deployment, ownership, or fault isolation. A distributed architecture introduces network failure modes, operational overhead, and data consistency complexity; it is not a default goal.
