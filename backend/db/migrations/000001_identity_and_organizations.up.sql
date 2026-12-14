-- ProcuraOS initial identity and organization foundation.
-- Tenant-owned tables use transaction-local app.user_id and app.org_id settings.
-- The application runtime role must not own these tables or have BYPASSRLS.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL,
    avatar_url TEXT,
    email_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    legal_name TEXT,
    country_code CHAR(2),
    default_currency CHAR(3) NOT NULL DEFAULT 'USD',
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE organization_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    role TEXT NOT NULL CHECK (role IN (
        'owner', 'admin', 'procurement_manager', 'procurement_officer',
        'finance_officer', 'manager', 'requester', 'auditor'
    )),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('invited', 'active', 'suspended')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (organization_id, user_id),
    UNIQUE (id, organization_id)
);

CREATE TABLE departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    code TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, organization_id),
    UNIQUE (organization_id, name),
    UNIQUE (organization_id, code)
);

CREATE TABLE branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    code TEXT,
    address TEXT,
    country_code CHAR(2),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, organization_id),
    UNIQUE (organization_id, name),
    UNIQUE (organization_id, code)
);

CREATE TABLE suppliers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    registration_number TEXT,
    tax_number TEXT,
    email TEXT,
    phone TEXT,
    website TEXT,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'suspended', 'rejected')),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, organization_id)
);

CREATE TABLE audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID,
    request_id TEXT,
    ip_address INET,
    user_agent TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX organization_memberships_user_idx ON organization_memberships(user_id, status);
CREATE INDEX departments_org_idx ON departments(organization_id);
CREATE INDEX branches_org_idx ON branches(organization_id);
CREATE INDEX suppliers_org_status_idx ON suppliers(organization_id, status);
CREATE INDEX audit_events_org_created_idx ON audit_events(organization_id, created_at DESC);
CREATE INDEX audit_events_entity_idx ON audit_events(organization_id, entity_type, entity_id);

CREATE FUNCTION app_current_user_id() RETURNS UUID
LANGUAGE SQL STABLE AS $$
    SELECT nullif(current_setting('app.user_id', true), '')::UUID
$$;

CREATE FUNCTION app_current_org_id() RETURNS UUID
LANGUAGE SQL STABLE AS $$
    SELECT nullif(current_setting('app.org_id', true), '')::UUID
$$;

ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE users FORCE ROW LEVEL SECURITY;
CREATE POLICY users_read_self_or_org_members ON users
    FOR SELECT
    USING (
        id = app_current_user_id()
        OR EXISTS (
            SELECT 1 FROM organization_memberships m
            WHERE m.user_id = users.id
              AND m.organization_id = app_current_org_id()
        )
    );
CREATE POLICY users_insert_self ON users
    FOR INSERT
    WITH CHECK (id = app_current_user_id());
CREATE POLICY users_update_self ON users
    FOR UPDATE
    USING (id = app_current_user_id())
    WITH CHECK (id = app_current_user_id());

ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE organizations FORCE ROW LEVEL SECURITY;
-- Organization creation is the one bootstrap operation performed before an
-- organization context exists. The creator can insert the initial organization;
-- subsequent reads and updates are restricted to the selected tenant.
CREATE POLICY organizations_tenant_read ON organizations
    FOR SELECT
    USING (
        id = app_current_org_id()
        OR created_by = app_current_user_id()
        OR EXISTS (
            SELECT 1 FROM organization_memberships m
            WHERE m.organization_id = organizations.id
              AND m.user_id = app_current_user_id()
        )
    );
CREATE POLICY organizations_creator_insert ON organizations
    FOR INSERT
    WITH CHECK (created_by = app_current_user_id());
CREATE POLICY organizations_tenant_update ON organizations
    FOR UPDATE
    USING (id = app_current_org_id())
    WITH CHECK (id = app_current_org_id());
CREATE POLICY organizations_tenant_delete ON organizations
    FOR DELETE
    USING (id = app_current_org_id());

ALTER TABLE organization_memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE organization_memberships FORCE ROW LEVEL SECURITY;
CREATE POLICY memberships_read_self_or_tenant ON organization_memberships
    FOR SELECT
    USING (user_id = app_current_user_id() OR organization_id = app_current_org_id());
CREATE POLICY memberships_write_tenant ON organization_memberships
    FOR ALL
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());

ALTER TABLE departments ENABLE ROW LEVEL SECURITY;
ALTER TABLE departments FORCE ROW LEVEL SECURITY;
CREATE POLICY departments_tenant_access ON departments
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());

ALTER TABLE branches ENABLE ROW LEVEL SECURITY;
ALTER TABLE branches FORCE ROW LEVEL SECURITY;
CREATE POLICY branches_tenant_access ON branches
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());

ALTER TABLE suppliers ENABLE ROW LEVEL SECURITY;
ALTER TABLE suppliers FORCE ROW LEVEL SECURITY;
CREATE POLICY suppliers_tenant_access ON suppliers
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());

ALTER TABLE audit_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_events FORCE ROW LEVEL SECURITY;
-- Audit records are append-only at the policy layer: there is deliberately no
-- UPDATE or DELETE policy. The runtime role should also receive only SELECT
-- and INSERT grants on this table.
CREATE POLICY audit_events_tenant_read ON audit_events
    FOR SELECT
    USING (organization_id = app_current_org_id());
CREATE POLICY audit_events_tenant_insert ON audit_events
    FOR INSERT
    WITH CHECK (organization_id = app_current_org_id());
