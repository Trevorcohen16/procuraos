-- Permit a verified OIDC identity to resolve its existing local user record.
-- These settings are installed only by the trusted authentication service after
-- validating the provider's ID token. They are transaction-local.
CREATE POLICY users_read_verified_oidc_identity ON users
    FOR SELECT
    USING (
        oidc_issuer = nullif(current_setting('app.oidc_issuer', true), '')
        AND oidc_subject = nullif(current_setting('app.oidc_subject', true), '')
    );
