# Architecture Decision Records

Architecture Decision Records (ADRs) document important technical choices, their context, alternatives, and consequences.

## Accepted decisions

| ID | Decision | Status |
|---|---|---|
| ADR-0001 | Use a modular monolith initially | Accepted |
| ADR-0002 | Use shared-schema PostgreSQL tenancy with defense in depth | Accepted |
| ADR-0003 | Use REST with an OpenAPI contract | Accepted |
| ADR-0004 | Use a transactional outbox for reliable events | Accepted |

New decisions should use the template below and be reviewed when they materially affect security, data integrity, operations, or developer experience.

## ADR template

```markdown
# ADR-NNNN: Short decision title

- Status: Proposed | Accepted | Superseded
- Date: YYYY-MM-DD

## Context
What problem or constraint requires a decision?

## Decision
What are we choosing?

## Alternatives considered
What credible alternatives were evaluated?

## Consequences
What becomes easier, harder, safer, or more expensive?

## Follow-up
What needs to be implemented or measured?
```
