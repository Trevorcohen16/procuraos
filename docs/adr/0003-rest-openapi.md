# ADR-0003: Use REST with an OpenAPI contract

- Status: Accepted
- Date: 2026-12-14

## Context

ProcuraOS must integrate with finance systems, supplier tools, customer applications, and developer-built extensions. Broad interoperability and clear documentation are priorities.

## Decision

Expose versioned REST APIs and maintain an OpenAPI specification as the source of truth for the public HTTP contract.

## Alternatives considered

- **GraphQL:** flexible querying, but adds schema and authorization complexity not required by the initial workflows.
- **gRPC-only:** useful for service-to-service communication, but less convenient for browser and third-party integrations.
- **Undocumented REST:** rejected because it makes client generation, compatibility, and integration harder.

## Consequences

- API changes must update the OpenAPI document.
- Contract validation and generated clients can be added to CI.
- Stable error formats, pagination, idempotency, and versioning conventions are required.
