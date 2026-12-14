# ADR-0004: Use a transactional outbox for reliable events

- Status: Accepted
- Date: 2026-12-14

## Context

Procurement actions often trigger notifications, audit integrations, and webhooks. Publishing an event separately from the database transaction can lose notifications or publish events for transactions that later roll back.

## Decision

Persist important domain events in an outbox table in the same database transaction as the business state change. A background worker dispatches committed events. Consumers must be idempotent.

## Alternatives considered

- **Direct external calls inside transactions:** rejected because network calls hold transactions open and cannot be rolled back reliably.
- **Publish to a broker before commit:** risks publishing events for rolled-back data.
- **Best-effort in-process callbacks:** can lose work on process failure.

## Consequences

- Outbox storage, dispatch status, retry, and observability are required.
- Delivery is at-least-once; consumers must deduplicate or be idempotent.
- The initial implementation can use PostgreSQL polling before introducing a dedicated message broker.
