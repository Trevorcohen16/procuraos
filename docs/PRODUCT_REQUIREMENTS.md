# Product Requirements — ProcuraOS

**Version:** 1.0  
**Status:** Initial baseline; subject to revision  
**Product type:** Open-core procurement management platform

## 1. Product vision

ProcuraOS helps organizations run transparent, controlled, and auditable purchasing operations. It brings supplier records, purchase requests, approvals, budgets, sourcing, and purchase orders into a coherent workflow.

### Problem

Purchasing processes are frequently fragmented across spreadsheets, email, messaging tools, and disconnected finance systems. This makes it difficult to enforce approval policies, understand committed spending, compare suppliers, and reconstruct decisions during an audit.

### Product goals

- Centralize the procurement lifecycle.
- Make approval authority and decision history explicit.
- Give teams visibility into budgets and commitments.
- Maintain reliable supplier and sourcing records.
- Provide secure APIs and practical self-hosting.
- Support organizations with multiple departments and locations.

### Non-goals for the initial release

- Replacing a complete accounting or ERP suite.
- Processing payments or holding customer funds.
- Automatically making supplier awards or financial approvals using AI.
- Building a full warehouse-management system.
- Supporting every jurisdiction-specific procurement regulation at launch.

## 2. Target customers

Initial ideal customer profile: organizations with approximately 20–500 employees, recurring purchasing activity, multiple departments, and a need for stronger financial oversight.

Priority segments:
1. NGOs and nonprofit organizations.
2. Mid-market businesses.
3. Educational and healthcare institutions.
4. Multi-location organizations and project-based operators.

The initial go-to-market focus may begin in Uganda and expand across African markets, while the product architecture remains globally usable.

## 3. Personas

| Persona | Primary needs |
|---|---|
| Employee / Requester | Create and track purchase requests |
| Department Manager | Review requests against departmental needs |
| Procurement Officer | Source suppliers and manage purchasing |
| Procurement Manager | Configure procurement operations |
| Finance Officer | Monitor budgets and commitments |
| Organization Owner | Manage organization settings and access |
| Supplier | Maintain supplier profile and respond to RFQs |
| Auditor | Review records and decision history |
| Platform Operator | Operate the ProcuraOS deployment |

Roles are starting templates. Authorization must be permission-based and scoped to an organization, not hardcoded to a role name.

## 4. Core workflows

### 4.1 Purchase request to purchase order

1. A requester creates a draft requisition.
2. The requester adds line items, business purpose, department, project, required date, and supporting files.
3. The requester submits the requisition.
4. The system validates required fields, permissions, and applicable budget policy.
5. An approval instance is created from the applicable workflow version.
6. Authorized approvers approve, reject, or request changes.
7. Once approved, procurement reviews the request and initiates sourcing where required.
8. Quotations are collected and evaluated when an RFQ is used.
9. An authorized buyer creates a purchase order from the approved request and selected supplier.
10. The order is issued and its lifecycle is tracked.
11. Goods or services can later be recorded as received.

Every state transition must be validated by the backend and recorded in the audit history.

### 4.2 Supplier onboarding

1. An authorized user creates or invites a supplier.
2. Supplier profile and contact details are recorded.
3. Required documents are uploaded to private object storage.
4. A reviewer checks the submission.
5. Verification status and reviewer decisions are recorded.
6. Only suppliers meeting the organization's configured policy can participate in restricted sourcing workflows.

### 4.3 Budget control

Budgets are allocated by an organization-defined dimension such as department, project, branch, or funding source. A purchase request may reserve or commit funds according to policy. Reservations must be released, adjusted, or converted in a controlled and auditable manner.

## 5. Functional requirements

### P0 — MVP critical

- Organization registration and configuration.
- Users, memberships, invitations, and organization switching.
- Permission-based authorization.
- Branch and department management.
- Supplier records and document metadata.
- Purchase request drafts, items, submission, and status tracking.
- Configurable sequential approval workflows.
- Approve, reject, and request-changes actions with reasons.
- Basic budget allocation and commitment controls.
- Purchase order creation from an approved request.
- Audit records for security- and finance-relevant actions.
- Organization-scoped list, search, filtering, and pagination.

### P1 — Early product expansion

- RFQs and supplier invitations.
- Quotation submission and comparison.
- Parallel and conditional approval steps.
- Project and funding-source dimensions.
- Goods receipt.
- Email and in-app notifications.
- CSV exports and operational reports.
- API keys or service credentials with scoped permissions.
- Webhooks with signed delivery and retry support.

### P2 — Advanced capabilities

- Invoice capture and purchase-order matching.
- Supplier performance indicators.
- Advanced analytics and anomaly detection.
- Enterprise SSO and directory provisioning.
- Advanced workflow designer.
- Additional accounting and ERP integrations.
- AI-assisted quotation summaries and spend insights.

## 6. Roles and permission examples

Permissions should describe actions and resources, for example:

- `supplier.read`, `supplier.create`, `supplier.update`, `supplier.verify`
- `purchase_request.create`, `purchase_request.submit`, `purchase_request.read`
- `purchase_request.approve`, `purchase_request.reject`
- `budget.read`, `budget.manage`
- `purchase_order.create`, `purchase_order.issue`
- `audit.read`, `organization.manage`

Authorization must consider the actor, active organization membership, permission, resource organization, resource state, and relevant separation-of-duties rules.

## 7. Non-functional requirements

- **Tenant isolation:** no cross-organization access through APIs, background jobs, exports, or storage.
- **Financial correctness:** decimal monetary representation, explicit currency, and transactional budget updates.
- **Auditability:** important actions have actor, organization, timestamp, resource, and correlation context.
- **Reliability:** critical state changes and event publication use transactional patterns.
- **Security:** secure sessions, least privilege, safe file handling, and secrets management.
- **Accessibility:** keyboard-operable interfaces, clear focus states, and semantic controls.
- **Performance:** pagination by default; query plans and indexes based on measured workloads.
- **Operability:** health checks, structured logs, metrics, traces, backups, and restore procedures.

## 8. MVP acceptance criteria

The MVP is acceptable when a test organization can:

1. Invite users and assign scoped permissions.
2. Register suppliers.
3. Create and submit a purchase request.
4. Route the request to authorized approvers.
5. Approve or reject it with a recorded reason.
6. Enforce budget availability under concurrent submissions.
7. Create a purchase order from an approved request.
8. Inspect a complete, organization-scoped audit history.

All criteria must be demonstrated through automated tests and a documented end-to-end scenario.

## 9. Product success measures

Initial measures to instrument:
- Time from request submission to final decision.
- Percentage of requests returned for missing information.
- Percentage of purchase orders linked to approved requests.
- Budget commitment accuracy.
- Supplier onboarding completion time.
- Workflow failure and notification delivery rates.
- Active organizations and recurring usage.

Metrics must be defined consistently before they are used for customer comparisons.
