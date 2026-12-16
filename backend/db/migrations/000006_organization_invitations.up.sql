-- Organization invitations use opaque random tokens; only SHA-256 hashes are stored.
-- Acceptance can resolve a token without granting access to the tenant itself.

CREATE TABLE organization_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email TEXT NOT NULL CHECK (email = lower(btrim(email)) AND email <> ''),
    role TEXT NOT NULL CHECK (role IN (
        'admin', 'procurement_manager', 'procurement_officer',
        'finance_officer', 'manager', 'requester', 'auditor'
    )),
    token_hash BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    invited_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    accepted_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at),
    CHECK ((accepted_at IS NULL) = (accepted_by IS NULL)),
    CHECK (NOT (accepted_at IS NOT NULL AND revoked_at IS NOT NULL))
);

CREATE INDEX organization_invitations_org_created_idx
    ON organization_invitations (organization_id, created_at DESC);

CREATE INDEX organization_invitations_pending_email_idx
    ON organization_invitations (organization_id, email, expires_at)
    WHERE accepted_at IS NULL AND revoked_at IS NULL;

ALTER TABLE organization_invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE organization_invitations FORCE ROW LEVEL SECURITY;

CREATE POLICY invitations_tenant_read ON organization_invitations
    FOR SELECT
    USING (organization_id = app_current_org_id());

-- The token-hash policy is deliberately limited to SELECT/UPDATE workflows
-- needed for accepting an invitation before tenant membership exists.
CREATE POLICY invitations_token_read ON organization_invitations
    FOR SELECT
    USING (
        token_hash = decode(nullif(current_setting('app.invitation_token_hash', true), ''), 'hex')
    );

CREATE POLICY invitations_tenant_insert ON organization_invitations
    FOR INSERT
    WITH CHECK (
        organization_id = app_current_org_id()
        AND invited_by = app_current_user_id()
    );

CREATE POLICY invitations_tenant_update ON organization_invitations
    FOR UPDATE
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());

CREATE POLICY invitations_token_accept ON organization_invitations
    FOR UPDATE
    USING (
        token_hash = decode(nullif(current_setting('app.invitation_token_hash', true), ''), 'hex')
        AND accepted_at IS NULL
        AND revoked_at IS NULL
        AND expires_at > now()
    )
    WITH CHECK (
        token_hash = decode(nullif(current_setting('app.invitation_token_hash', true), ''), 'hex')
        AND accepted_at IS NOT NULL
        AND accepted_by = app_current_user_id()
        AND revoked_at IS NULL
    );
