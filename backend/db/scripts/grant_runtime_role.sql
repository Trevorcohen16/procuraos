-- Run once, after applying the schema migrations, as the database administrator.
-- The password is passed by psql as a safely quoted variable from the local environment.
CREATE ROLE procuraos_app
    LOGIN
    PASSWORD :'app_password'
    NOSUPERUSER
    NOCREATEDB
    NOCREATEROLE
    NOINHERIT
    NOBYPASSRLS;

GRANT CONNECT ON DATABASE :"database_name" TO procuraos_app;
GRANT USAGE ON SCHEMA public TO procuraos_app;

GRANT SELECT, INSERT, UPDATE, DELETE
ON users, organizations, organization_memberships, departments, branches, suppliers, supplier_contacts, supplier_documents
TO procuraos_app;

GRANT SELECT, INSERT ON auth_sessions TO procuraos_app;
GRANT UPDATE (revoked_at) ON auth_sessions TO procuraos_app;

-- Invitation tokens are stored only as hashes. The runtime can create invitations
-- and change only acceptance/revocation state after creation.
GRANT SELECT, INSERT ON organization_invitations TO procuraos_app;
GRANT UPDATE (accepted_at, accepted_by, revoked_at) ON organization_invitations TO procuraos_app;
-- Audit events are append-only for the application runtime role.
GRANT SELECT, INSERT ON audit_events TO procuraos_app;
