DROP TABLE IF EXISTS auth_sessions;
DROP INDEX IF EXISTS users_oidc_identity_unique;
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_oidc_identity_pair_check,
    DROP COLUMN IF EXISTS oidc_subject,
    DROP COLUMN IF EXISTS oidc_issuer;
