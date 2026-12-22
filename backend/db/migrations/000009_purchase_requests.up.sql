-- Core purchase requests and immutable-at-submit line snapshots.
CREATE TABLE purchase_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    request_number BIGINT GENERATED ALWAYS AS IDENTITY,
    title TEXT NOT NULL CHECK (length(btrim(title)) BETWEEN 3 AND 200),
    description TEXT NOT NULL DEFAULT '' CHECK (length(description) <= 5000),
    currency_code CHAR(3) NOT NULL,
    needed_by DATE,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','submitted','cancelled')),
    requested_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    submitted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, organization_id),
    CHECK ((status = 'submitted' AND submitted_at IS NOT NULL) OR (status <> 'submitted' AND submitted_at IS NULL))
);
CREATE TABLE purchase_request_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    request_id UUID NOT NULL,
    description TEXT NOT NULL CHECK (length(btrim(description)) BETWEEN 1 AND 500),
    quantity NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    unit_price_minor BIGINT NOT NULL CHECK (unit_price_minor >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (request_id, organization_id) REFERENCES purchase_requests(id, organization_id) ON DELETE CASCADE
);
CREATE INDEX purchase_requests_org_created_idx ON purchase_requests(organization_id, created_at DESC);
CREATE INDEX purchase_requests_org_status_idx ON purchase_requests(organization_id, status, created_at DESC);
CREATE INDEX purchase_request_items_request_idx ON purchase_request_items(organization_id, request_id);
ALTER TABLE purchase_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY purchase_requests_tenant_access ON purchase_requests
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());
ALTER TABLE purchase_request_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_request_items FORCE ROW LEVEL SECURITY;
CREATE POLICY purchase_request_items_tenant_access ON purchase_request_items
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());
