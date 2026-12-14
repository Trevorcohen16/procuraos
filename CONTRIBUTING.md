# Contributing to ProcuraOS

Thank you for your interest in contributing.

ProcuraOS is in early development. Before implementing a substantial feature, open an issue to discuss the problem, scope, and proposed approach.

## Development principles

- Keep changes focused and reviewable.
- Preserve module boundaries.
- Enforce authorization on the server.
- Treat tenant isolation as a security requirement.
- Add tests for behavior changes.
- Update API and architecture documentation when contracts change.
- Never commit credentials, customer data, or private documents.

## Suggested workflow

1. Open or find an issue.
2. Discuss significant design changes before coding.
3. Create a focused branch.
4. Implement the change with tests.
5. Run formatting, linting, and tests.
6. Update documentation.
7. Open a pull request describing the change, testing performed, and any migration or security impact.

## Pull request checklist

- [ ] The change addresses an agreed issue.
- [ ] Tests cover relevant behavior.
- [ ] Authorization and tenant boundaries are considered.
- [ ] Database migrations are included when needed.
- [ ] API documentation is updated when needed.
- [ ] No secrets or sensitive data are included.
- [ ] User-facing behavior is documented.

## Security issues

Do not disclose vulnerabilities in public issues. Follow [SECURITY.md](SECURITY.md).

## Code of conduct

Be respectful, constructive, inclusive, and professional in all project discussions.
