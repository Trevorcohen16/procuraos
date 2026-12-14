-- Stable external identity mapping and revocable server-side sessions.
-- Never use email alone to link an external identity to an existing account.

ALTER TABLE users
    ADD COLUMN oidc_issuer TEXT,
    ADD COLUMN oidc_subject TEXT,
    ADD CONSTRAINT users_oidc_identity_pair_check
        CHECK ((oidc_issuer IS NULL) = (oidc_subject IS NULL));

CREATE UNIQUE INDEX users_oidc_identity_unique
    ON users (oidc_issuer, oidc_subject)
    WHERE oidc_issuer IS NOT NULL AND oidc_subject IS NOT NULL;

CREATE TABLE auth_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (octet_length(token_hash) = 32),
    CHECK (expires_at > created_at)
);

CREATE INDEX auth_sessions_user_active_idx
    ON auth_sessions (user_id, expires_at)
    WHERE revoked_at IS NULL;

ALTER TABLE auth_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_sessions FORCE ROW LEVEL SECURITY;

CREATE POLICY auth_sessions_read_self ON auth_sessions
    FOR SELECT
    USING (user_id = app_current_user_id());

CREATE POLICY auth_sessions_insert_self ON auth_sessions
    FOR INSERT
    WITH CHECK (user_id = app_current_user_id());

CREATE POLICY auth_sessions_update_self ON auth_sessions
    FOR UPDATE
    USING (user_id = app_current_user_id())
    WITH CHECK (user_id = app_current_user_id());
