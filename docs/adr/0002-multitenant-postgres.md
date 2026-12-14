# ADR-0002: Use shared-schema PostgreSQL tenancy with defense in depth

- Status: Accepted
- Date: 2026-12-14

## Context

The first product release must support multiple organizations without requiring a separate database deployment for every tenant. Procurement data is sensitive, so accidental cross-tenant access is a critical risk.

## Decision

Use a shared PostgreSQL database and schema. Organization-owned records carry an organization identifier. Enforce tenant scope in application services and queries, and use PostgreSQL Row-Level Security as an additional database boundary.

Tenant context must be set transaction-locally when using pooled connections. The runtime role must not bypass RLS.

## Alternatives considered

- **Database per tenant:** stronger physical separation but higher provisioning and operational complexity for the initial stage.
- **Schema per tenant:** introduces migration and schema-management complexity.
- **Application-only filtering:** insufficient defense in depth for sensitive organization data.

## Consequences

- Tenant-aware foreign keys, unique constraints, indexes, and tests are required.
- Background jobs and file access must carry and validate tenant context.
- RLS policies and connection-pool behavior require dedicated integration tests.
- Some large customers may later require isolated deployments or databases.
