-- Resolve a session from a one-way hash installed by trusted HTTP middleware.
-- The browser's raw bearer token is never stored in PostgreSQL.
CREATE POLICY auth_sessions_resolve_by_hash ON auth_sessions
    FOR SELECT
    USING (
        token_hash = decode(nullif(current_setting('app.session_token_hash', true), ''), 'hex')
        AND revoked_at IS NULL
        AND expires_at > now()
    );

CREATE POLICY auth_sessions_revoke_by_hash ON auth_sessions
    FOR UPDATE
    USING (
        token_hash = decode(nullif(current_setting('app.session_token_hash', true), ''), 'hex')
        AND revoked_at IS NULL
    )
    WITH CHECK (token_hash = decode(nullif(current_setting('app.session_token_hash', true), ''), 'hex'));
