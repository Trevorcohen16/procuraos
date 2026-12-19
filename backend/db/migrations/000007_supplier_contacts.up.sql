-- Supplier contacts are tenant-owned records linked to a supplier in the same organization.
CREATE TABLE supplier_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    name TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 200),
    title TEXT CHECK (title IS NULL OR length(title) <= 120),
    email TEXT CHECK (email IS NULL OR length(email) <= 254),
    phone TEXT CHECK (phone IS NULL OR length(phone) <= 50),
    is_primary BOOLEAN NOT NULL DEFAULT false,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (supplier_id, organization_id)
        REFERENCES suppliers(id, organization_id) ON DELETE CASCADE,
    UNIQUE (id, organization_id)
);

CREATE INDEX supplier_contacts_supplier_idx
    ON supplier_contacts (organization_id, supplier_id, created_at);

CREATE UNIQUE INDEX supplier_contacts_one_primary_idx
    ON supplier_contacts (organization_id, supplier_id)
    WHERE is_primary;

ALTER TABLE supplier_contacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE supplier_contacts FORCE ROW LEVEL SECURITY;

CREATE POLICY supplier_contacts_tenant_access ON supplier_contacts
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());
