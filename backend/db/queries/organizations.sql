-- name: SetTenantContext :exec
SELECT
    set_config('app.user_id', sqlc.arg(user_id)::text, true),
    set_config('app.org_id', sqlc.arg(org_id)::text, true);

-- name: GetUserByID :one
SELECT id, email, full_name, avatar_url, email_verified_at, created_at, updated_at
FROM users
WHERE id = sqlc.arg(id)::uuid;

-- name: GetOrganizationByID :one
SELECT id, name, slug, legal_name, country_code, default_currency, created_by, created_at, updated_at
FROM organizations
WHERE id = sqlc.arg(id)::uuid;

-- name: CreateOrganization :one
INSERT INTO organizations (name, slug, legal_name, country_code, default_currency, created_by)
VALUES (
    sqlc.arg(name),
    sqlc.arg(slug),
    sqlc.narg(legal_name),
    sqlc.narg(country_code),
    COALESCE(sqlc.narg(default_currency), 'USD'),
    sqlc.arg(created_by)::uuid
)
RETURNING id, name, slug, legal_name, country_code, default_currency, created_by, created_at, updated_at;

-- name: CreateOrganizationMembership :one
INSERT INTO organization_memberships (organization_id, user_id, role, status)
VALUES (
    sqlc.arg(organization_id)::uuid,
    sqlc.arg(user_id)::uuid,
    sqlc.arg(role),
    COALESCE(sqlc.narg(status), 'active')
)
RETURNING id, organization_id, user_id, role, status, created_at;

-- name: ListOrganizationMemberships :many
SELECT
    m.id,
    m.organization_id,
    m.user_id,
    m.role,
    m.status,
    m.created_at,
    u.email,
    u.full_name,
    u.avatar_url
FROM organization_memberships m
JOIN users u ON u.id = m.user_id
WHERE m.organization_id = sqlc.arg(organization_id)::uuid
ORDER BY m.created_at ASC;
