# Database

ProcuraOS uses PostgreSQL. Versioned schema changes live in `migrations/` and
SQLC query definitions will live in `queries/`.

## Tenant context and row-level security

Every request that accesses tenant-owned data must:

1. Authenticate the user.
2. Resolve an active organization membership.
3. Begin a database transaction.
4. Set `app.user_id` and `app.org_id` with transaction-local settings
   (`SELECT set_config('app.user_id', $1, true)` and
   `SELECT set_config('app.org_id', $1, true)`).
5. Run all tenant queries through that transaction.
6. Commit or roll back before returning the connection to the pool.

The third argument to `set_config` is `true`, making the setting local to the
transaction. Never use session-level tenant settings with pooled connections:
a reused connection could otherwise retain another request's tenant context.

Run migrations with a dedicated schema-owner role. The application runtime role
must be a separate non-owner role and must not have `BYPASSRLS`. Do not run the
application as a PostgreSQL superuser. RLS is defense in depth; application
authorization is still required.

The membership SELECT policy intentionally permits a user to read their own
membership rows before an organization context has been selected. It does not
grant access to another organization's business records.

## Money

Store monetary values as PostgreSQL `NUMERIC` with an explicit ISO 4217
currency code. Never use floating-point types for financial calculations.

## Audit event integrity

Audit events are append-only under the migration's row-level security policies:
the runtime role can read and insert rows within the active tenant context, but
there are no UPDATE or DELETE policies. Its SQL grants must also omit UPDATE
and DELETE. Administrative retention or legal-erasure procedures should use a
separate, reviewed operational process rather than the application request path.

The migration creates the schema and policies, not production database roles.
Provision the schema-owner and runtime roles separately during deployment.

## Local database workflow

1. Copy `.env.example` to `.env` and change the local database password if needed.
2. Start services with `make infra-up`.
3. Apply the schema with `make db-migrate-up`.
4. Create the restricted application role with `make db-create-runtime-role`.
5. Start the API with `cd backend && set -a && . ../.env && set +a && go run ./cmd/api`
   (on Windows, set `DATABASE_URL` in the shell before running the API).

The migration runner is a separate one-shot container. It uses the PostgreSQL
service name on the Compose network, while the API uses `localhost` because it
runs on the host. The database password in a connection URL must be URL-encoded
if it contains reserved URL characters.

To roll back only the latest migration in a disposable development database,
run `make db-migrate-down`. Review migration rollback implications before
using this operation with valuable data.

## First query set

The initial SQLC query definitions are in `queries/organizations.sql`. They
cover transaction-local tenant context, user and organization lookup,
organization creation, membership creation, and membership listing. SQLC
generates typed Go methods from these statements; generated code should be
committed alongside the query definitions once generation is added to the
developer toolchain.

Organization bootstrap must set only the authenticated user context first,
insert the organization, then set the newly created organization context and
insert the initial owner membership—all inside one transaction. The creator
SELECT policy allows the organization insert's `RETURNING` row to be read
before the tenant context is established.

## Runtime database role

The Compose PostgreSQL container's `POSTGRES_USER` is the administrative
bootstrap account used only for migrations and local database administration.
After applying migrations, run `make db-create-runtime-role`. This creates
`procuraos_app` with `NOSUPERUSER`, `NOBYPASSRLS`, and table-level grants.
The API's `DATABASE_URL` must use this restricted role, never the bootstrap
administrator. The local application password is supplied through
`POSTGRES_APP_PASSWORD`; replace the example value before using a shared
environment. Re-running the one-time role creation command will fail if the role
already exists.

## PostgreSQL integration tests

The Go integration test in `internal/dbtest` uses two independent database
connections: an administrative connection to create isolated fixtures, and the
restricted `procuraos_app` connection to exercise the real row-level security
policies. It verifies tenant-scoped reads, cross-tenant write rejection,
transaction-local context cleanup when a pooled connection is reused, and
append-only audit permissions.

Set `PROCURAOS_TEST_ADMIN_URL` and `PROCURAOS_TEST_DATABASE_URL` to run the
test locally. The database must already have the migration applied and the
runtime role created. The CI workflow provisions a fresh PostgreSQL service,
applies the migration, creates the restricted role, and runs this test on every
push and pull request.
