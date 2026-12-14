# ProcuraOS Open-Core and Commercial Edition Strategy

## 1. Product structure

ProcuraOS will be developed as one product with two distribution/licensing tracks:

1. **ProcuraOS Community** — the public, free, open-source edition in this repository.
2. **ProcuraOS Business / Enterprise** — paid commercial offerings that extend the Community foundation.

The intention is not to create two unrelated products or maintain two copies of the same application. Community is the foundation; commercial capabilities are separately packaged extensions with documented compatibility.

## 2. Community edition

**License:** MIT, as currently represented by the repository LICENSE file.

Community is intended for individuals, NGOs, small and mid-sized organizations, developers, and self-hosting teams.

The Community edition should include the complete essential procurement lifecycle as it matures:

- Organization and membership management.
- Secure authentication and basic role-based access control.
- Tenant isolation and essential security controls.
- Supplier directory and supplier records.
- Purchase requests and line items.
- Standard approval workflow.
- Basic budget tracking and controls.
- RFQs and quotation comparison.
- Purchase orders and basic receiving.
- Essential audit history.
- Standard reports and exports.
- Public API documentation and core integration hooks.
- Docker-based self-hosting and upgrade documentation.

Community must be genuinely useful without a paid license. Essential security, data export, tenant isolation, and basic auditability must never be withheld as upgrade pressure.

## 3. Paid editions

Commercial packaging will be validated with real customer needs before final pricing is published. The following is a product direction, not a final price list.

### Business — paid

Target: growing organizations that need more automation, collaboration and operational visibility.

Potential capabilities:
- Advanced approval workflow builder and conditional routing.
- Approval delegation, escalation and out-of-office rules.
- Multi-branch administration and consolidated reporting.
- Advanced supplier performance analytics.
- Scheduled reports and richer exports.
- Accounting integrations and automation connectors.
- Priority support and assisted onboarding.
- Optional managed hosting.

### Enterprise — custom or annual contract

Target: larger organizations, NGOs, public-interest organizations and multi-entity groups with complex controls.

Potential capabilities:
- Enterprise SSO and directory provisioning (SAML/OIDC, SCIM where appropriate).
- Advanced policy controls and separation-of-duties configuration.
- Multi-entity and complex organizational structures.
- Advanced audit retention, compliance exports and governance tooling.
- Dedicated integration support and private connectors.
- Advanced analytics and organization-wide spend intelligence.
- High-availability deployment options, private networking and deployment assistance.
- Service-level commitments, dedicated support and onboarding.

### Hosted service

A hosted subscription may be offered as a separate purchasing option or bundled with Business/Enterprise. Self-hosting Community remains available.

Hosted plans may be priced by organization size, active users, usage, support level or a combination. Avoid pricing that penalizes basic read-only participation or discourages transparent procurement.

## 4. Feature boundary rules

The following remain part of Community:
- Authentication and secure session handling.
- Authorization and tenant isolation.
- Basic roles and permissions.
- Core supplier and procurement records.
- Standard request, approval and purchase-order workflow.
- Essential audit history.
- Data export and reasonable backup/restore capability.
- Security fixes and vulnerability disclosures.

Potential paid differentiators:
- Advanced workflow configuration and automation.
- Enterprise identity and directory integrations.
- Advanced multi-entity administration.
- Premium integrations and analytics.
- Hosted operations, managed backups and operational support.
- Advanced compliance and retention administration.
- Contractual support and service-level commitments.

A feature belongs in a paid edition because it delivers additional enterprise value or ongoing service cost—not because Community has been deliberately made unsafe or unusable.

## 5. Architecture and repository strategy

- Keep the public Community code in this repository.
- Keep commercial modules in a separate private repository or private package boundary when implementation begins.
- Define stable interfaces and extension points in Community before commercial modules depend on them.
- Do not copy the Community codebase into a second private fork.
- Keep shared domain models and security enforcement in the Community foundation.
- Use server-side entitlement checks for commercial features; never rely only on hiding frontend controls.
- Test that missing, expired or invalid commercial entitlements do not disable core Community workflows.
- Maintain a compatibility matrix between Community releases and commercial modules.
- Publish the Community API contracts and supported extension points.

Do not introduce complex plugin infrastructure prematurely. First complete the modular monolith and establish a real extension use case.

## 6. Pricing principles

Final prices are not set yet. Pricing should follow customer discovery, competitor research and operating-cost estimates.

Evaluate:
- Per-organization pricing versus per-active-user pricing.
- Monthly and annual billing.
- NGO and small-organization discounts.
- Local and regional payment realities alongside international payment methods.
- Hosted infrastructure and support costs.
- A clear self-hosted Community option.
- Transparent feature and usage limits.

Avoid inventing prices before validating willingness to pay. Publish a clear comparison table when packaging is ready.

## 7. Legal and governance checkpoints

The current repository contains an MIT license. Before launching paid proprietary extensions:
- Review ownership and contributor rights.
- Establish a contributor license policy if needed for commercial distribution.
- Review trademark and product-name protection.
- Define commercial module terms and hosted-service terms.
- Ensure third-party dependencies permit the intended distribution model.
- Clearly distinguish open-source code from proprietary commercial modules.

This document is a product and engineering strategy, not legal advice. Obtain qualified legal review before commercial release.

## 8. Success criteria

The open-core model is successful when:
- Community solves a real procurement problem on its own.
- Self-hosting is documented and practical.
- Contributors can understand and extend the public codebase.
- Paid features provide additional measurable value.
- Customers can upgrade without losing Community data or workflow history.
- Security fixes are delivered to all affected editions.
- Commercial packaging supports sustainable development without fragmenting the product.
