# Development Roadmap — ProcuraOS

**Current stage:** Product and architecture foundation  
**Planning note:** Milestones are outcome-based. Dates will be estimated after the first runnable baseline.

## Guiding approach

Build a useful end-to-end procurement workflow in small, verifiable increments. Develop backend and frontend together. Do not add infrastructure or abstractions without a concrete need.

## Milestone 0 — Repository and developer experience

### Work
- Establish monorepo layout.
- Add Go module and backend entry point.
- Add Next.js application.
- Add PostgreSQL and Redis development services.
- Add configuration and secret-handling conventions.
- Add health checks and structured logging.
- Add Makefile and local development documentation.
- Add GitHub Actions for formatting, linting, type checks, and tests.

### Acceptance
- A developer can clone the repository and follow documented setup steps.
- Frontend and backend start locally.
- Database migrations run against a clean database.
- CI runs on pull requests and main branch changes.

## Milestone 1 — Identity and organization foundation

### Work
- User identity and authentication.
- Organization creation and settings.
- Memberships and invitations.
- Organization switching.
- Branches and departments.
- Permission catalog and role assignments.
- Tenant-scoped database access and RLS.

### Acceptance
- A user can belong to multiple organizations.
- Membership is required to access organization resources.
- Automated tests prove cross-tenant reads and writes are rejected.
- Pooled database connections cannot leak tenant context.

## Milestone 2 — Supplier management

### Work
- Supplier profile CRUD.
- Contacts and categories.
- Private document upload.
- Verification workflow.
- Supplier activity history.

### Acceptance
- Supplier records are organization-scoped.
- Uploads are authorized and private.
- Verification decisions are traceable.

## Milestone 3 — Purchase requests

### Work
- Draft requisitions.
- Line items and attachments.
- Department and project references.
- Submission validation.
- Request status and history.

### Acceptance
- Users can create and submit valid requests.
- Invalid transitions are rejected by the backend.
- Duplicate submissions are handled safely.

## Milestone 4 — Approval workflows

### Work
- Versioned workflow definitions.
- Sequential approval stages.
- Approver assignment.
- Approve, reject, and request-changes actions.
- Separation-of-duties rules.
- Approval notifications through the outbox.

### Acceptance
- Only assigned, authorized approvers can act.
- Self-approval policy is enforced.
- Concurrent or repeated decisions cannot corrupt workflow state.
- Every decision has an actor, timestamp, and reason where required.

## Milestone 5 — Budget controls

### Work
- Budget periods and allocations.
- Department/project dimensions.
- Commitment and release ledger.
- Budget utilization view.
- Concurrency-safe reservation.

### Acceptance
- Concurrent requests cannot exceed configured available budget.
- Commitment-to-actual transitions do not double count.
- All financial movements are traceable and currency-aware.

## Milestone 6 — Sourcing and purchase orders

### Work
- RFQ creation and supplier invitations.
- Quotation submission and comparison.
- Evaluation records.
- Purchase-order generation and issue.
- Order status history.

### Acceptance
- Only eligible suppliers can respond.
- Awards follow configured authorization rules.
- Purchase orders are linked to approved procurement records.
- Order identifiers are unique within the defined scope.

## Milestone 7 — Audit, notifications, and reporting

### Work
- Audit event coverage.
- Outbox dispatcher and retries.
- In-app and email notifications.
- Search, filters, exports, and basic reports.
- Operational dashboards.

### Acceptance
- Critical business actions have audit coverage.
- Failed asynchronous deliveries are observable and retryable.
- Reports respect tenant permissions and currency rules.

## Milestone 8 — Community MVP release

### Work
- End-to-end tests.
- Accessibility review.
- Security review and threat model.
- Backup and restore test.
- Docker deployment guide.
- API documentation.
- Demo environment and seed data.
- Release notes and support policy.

### Acceptance
A new organization can complete the core request → approval → purchase-order workflow without manual database intervention.

## Milestone 9 — Advanced and enterprise capabilities

Potential work:
- RFQ scoring and advanced sourcing.
- Advanced approval conditions and delegation.
- Enterprise SSO and directory provisioning.
- Accounting and ERP integrations.
- Advanced analytics.
- AI-assisted quotation summaries and spend insights.
- Advanced audit retention and compliance controls.
- Enterprise deployment and support features.

AI outputs must be advisory, explainable, and reviewed by authorized humans. AI must not independently approve purchases or execute financial actions.

## Quality gates for every milestone

- Unit tests for domain rules.
- Integration tests for persistence and transactions.
- Authorization and tenant-isolation tests.
- API contract updates.
- Database migration tests.
- Frontend type checks and accessibility checks.
- Dependency and secret scanning.
- Documentation updates.

## Current next action

Complete Milestone 0 by creating the runnable Go API and Next.js application, Docker Compose services, environment examples, database migration tooling, and CI workflows. Then verify the complete local developer setup before implementing identity.
