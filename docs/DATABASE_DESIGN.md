# Database Design — ProcuraOS

**Database:** PostgreSQL  
**Status:** Logical model; physical migrations will be introduced incrementally.

## 1. Design principles

- Use relational constraints to protect business invariants.
- Use UUID primary keys for externally referenced records.
- Add `organization_id` to organization-owned data.
- Use explicit foreign keys and indexes.
- Store timestamps in UTC using `timestamptz`.
- Store monetary amounts as `numeric`, never binary floating point.
- Keep audit and financial history traceable.
- Prefer explicit status transitions over destructive deletion.

## 2. Initial domain groups

### Identity and organization

- `users`: global user identity and profile.
- `organizations`: tenant root.
- `organization_settings`: tenant configuration.
- `memberships`: user-to-organization relationship and membership status.
- `invitations`: pending organization invitations.
- `branches`: organization locations.
- `departments`: organization departments.
- `roles`: organization-scoped role definitions.
- `permissions`: permission catalog.
- `role_permissions`: role-to-permission mapping.
- `membership_roles`: role assignments to memberships.

A user may belong to multiple organizations. A membership is the authorization boundary for a user within one organization.

### Suppliers

- `suppliers`: organization-owned supplier profile.
- `supplier_contacts`: supplier contact persons.
- `supplier_documents`: private document metadata.
- `supplier_verification_events`: verification decisions and history.
- `supplier_categories`: organization-specific categories.

### Procurement and approvals

- `purchase_requests`: requisition header and lifecycle.
- `purchase_request_items`: requested goods or services.
- `purchase_request_attachments`: attachment metadata.
- `approval_workflows`: versioned workflow definitions.
- `approval_steps`: configured stages and rules.
- `approval_instances`: workflow execution for a business record.
- `approval_actions`: immutable approval decisions.

### Budgets and sourcing

- `budgets`: budget envelope and period.
- `budget_allocations`: department, branch, project, or funding allocation.
- `budget_transactions`: reservations, releases, adjustments, and actuals.
- `rfqs`: request-for-quotation header.
- `rfq_suppliers`: invited suppliers.
- `supplier_quotations`: supplier response headers.
- `quotation_items`: quoted line items.
- `quotation_evaluations`: evaluation criteria and decisions.

### Orders and platform

- `purchase_orders`: order header and lifecycle.
- `purchase_order_items`: order lines.
- `goods_receipts`: receipt header.
- `goods_receipt_items`: quantities received.
- `audit_logs`: protected audit events.
- `notifications`: in-app notification records.
- `outbox_events`: durable event publication.
- `webhook_endpoints` and `webhook_deliveries`: integration delivery records.

## 3. Core relationships

```text
Organization
  ├── Branches
  ├── Departments
  ├── Memberships ── Users
  │      └── Membership Roles ── Roles ── Permissions
  ├── Suppliers ── Supplier Documents
  ├── Budgets ── Budget Allocations ── Budget Transactions
  ├── Purchase Requests ── Request Items
  │      └── Approval Instances ── Approval Actions
  │      └── RFQs ── Supplier Quotations
  │                    └── Quotation Items
  └── Purchase Orders ── Purchase Order Items
                         └── Goods Receipts
```

## 4. Tenant integrity

For organization-owned tables:
- Include non-null `organization_id` unless a documented exception applies.
- Add a foreign key to `organizations(id)`.
- Use composite uniqueness where needed, such as `UNIQUE (organization_id, id)`.
- Use composite foreign keys for relationships that must remain within one organization.
- Include organization scope in unique business identifiers and indexes.

RLS policies must be enabled and tested for tenant-owned tables. Application queries must still explicitly scope tenant data. The runtime role must not bypass RLS.

Tenant context must be transaction-local to avoid leaking context across pooled database connections. Test this behavior under connection reuse.

## 5. Monetary and budget integrity

Represent money as a decimal amount plus an ISO currency code. Use PostgreSQL `numeric` with a deliberate precision and scale selected for supported currencies. Do not assume every currency has two decimal places.

Do not aggregate different currencies without an explicit conversion policy and recorded exchange-rate provenance.

Track budget movements as ledger-like transactions rather than relying only on a mutable `spent_amount` field.

A simplified availability model:

```text
Available = Allocated - Active Commitments - Actuals Not Already Consumed
```

The exact accounting transition from commitment to actual must avoid double counting. Budget reservation and adjustment operations must be transactional and safe under concurrent requests, using appropriate row locking or atomic conditional updates.

## 6. Status and lifecycle

Use explicit, documented state machines for purchase requests, approvals, suppliers, RFQs, and purchase orders.

State transitions must:
- Validate the current state.
- Validate actor permissions.
- Validate required business conditions.
- Persist the transition and audit event atomically.
- Prevent stale or duplicate actions through optimistic concurrency or idempotency controls where appropriate.

## 7. Audit records

Audit records should capture:
- Organization ID, where applicable.
- Actor and actor type.
- Action and outcome.
- Resource type and identifier.
- Timestamp.
- Request/correlation identifier.
- Relevant before/after values or a safe change summary.

Never log passwords, tokens, secrets, or unnecessary sensitive document contents. Restrict update/delete privileges on audit storage. Stronger tamper-evidence or external archival can be introduced for regulated deployments.

## 8. Indexing strategy

Initial candidates:
- `memberships(user_id, organization_id)`
- `suppliers(organization_id, status)`
- `purchase_requests(organization_id, status, created_at)`
- `approval_instances(organization_id, assignee_membership_id, status)`
- `budgets(organization_id, period_start, period_end)`
- `purchase_orders(organization_id, status, created_at)`
- `audit_logs(organization_id, occurred_at)`

Indexes must be validated against real query patterns using `EXPLAIN (ANALYZE, BUFFERS)`. Avoid indexing every column by default.

## 9. Deletion and retention

- Prefer status transitions and archival for financial records.
- Do not cascade-delete purchase, approval, or audit history when a user or supplier is deactivated.
- Define retention and privacy policies before production use.
- Use soft deletion only where it has a clear lifecycle and uniqueness strategy.
- Document how personal data is handled when a user requests account removal.

## 10. Migration strategy

- Store ordered, versioned SQL migrations.
- Review both up and down behavior; destructive rollback may require a forward repair migration instead.
- Run migrations in CI against a clean database.
- Never edit a migration already applied to shared environments.
- Separate schema migration credentials from normal application credentials.
- Add RLS policies and tests alongside the tables they protect.

The first physical schema will be delivered in small, reviewable migrations beginning with organizations, users, and memberships.
