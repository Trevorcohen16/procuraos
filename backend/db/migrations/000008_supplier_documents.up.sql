-- Supplier files are private object-store references; never persist public URLs.
-- Verification state is controlled by the supplier service's explicit permission checks.
CREATE TABLE supplier_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    document_type TEXT NOT NULL CHECK (
        document_type IN ('registration', 'tax', 'insurance', 'banking', 'certification', 'other')
    ),
    file_name TEXT NOT NULL CHECK (length(btrim(file_name)) BETWEEN 1 AND 255),
    content_type TEXT NOT NULL CHECK (
        content_type IN ('application/pdf', 'image/jpeg', 'image/png')
    ),
    byte_size BIGINT NOT NULL CHECK (byte_size BETWEEN 1 AND 26214400),
    sha256 BYTEA NOT NULL CHECK (octet_length(sha256) = 32),
    object_key TEXT NOT NULL UNIQUE CHECK (length(btrim(object_key)) BETWEEN 1 AND 512),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'verified', 'rejected')),
    verification_note TEXT CHECK (verification_note IS NULL OR length(verification_note) <= 2000),
    verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
    verified_at TIMESTAMPTZ,
    expires_at DATE,
    uploaded_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (supplier_id, organization_id)
        REFERENCES suppliers(id, organization_id) ON DELETE CASCADE,
    UNIQUE (id, organization_id),
    CHECK (
        (status = 'pending' AND verified_by IS NULL AND verified_at IS NULL)
        OR (status IN ('verified', 'rejected') AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
    )
);

CREATE INDEX supplier_documents_supplier_idx
    ON supplier_documents (organization_id, supplier_id, created_at DESC);
CREATE INDEX supplier_documents_status_idx
    ON supplier_documents (organization_id, status, created_at DESC);

ALTER TABLE supplier_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE supplier_documents FORCE ROW LEVEL SECURITY;

CREATE POLICY supplier_documents_tenant_access ON supplier_documents
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());
