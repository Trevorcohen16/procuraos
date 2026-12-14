# ADR-0001: Use a modular monolith initially

- Status: Accepted
- Date: 2026-12-14

## Context

ProcuraOS is an early-stage product with a small engineering team. Its domains need clear boundaries, but operating multiple independently deployed services would add infrastructure, observability, deployment, and data-consistency overhead before there is evidence that this complexity is needed.

## Decision

Build the backend as one deployable Go application organized into domain modules. Keep module interfaces explicit and isolate domain logic from transport and persistence details.

## Alternatives considered

- **Microservices from day one:** rejected due to operational overhead and distributed consistency complexity.
- **Unstructured monolith:** rejected because it allows domain boundaries to erode and makes future change difficult.

## Consequences

- One primary API deployment is simpler to develop and operate.
- Modules can be tested independently at the application and domain layers.
- Background workers may run as a separate process from the same codebase.
- Service extraction remains possible if scaling or ownership needs justify it.
- Module boundaries must be actively enforced in code review and tests.
