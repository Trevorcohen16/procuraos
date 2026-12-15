-- Session revocation is intentionally narrower than general self-service updates.
-- The application may revoke only the exact session identified by its hash.
DROP POLICY IF EXISTS auth_sessions_update_self ON auth_sessions;
