package dbtest

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/supplier"
	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSupplierContactsAreTenantScopedAndAudited(t *testing.T) {
	appURL, adminURL := os.Getenv("PROCURAOS_TEST_DATABASE_URL"), os.Getenv("PROCURAOS_TEST_ADMIN_URL")
	if appURL == "" || adminURL == "" {
		t.Skip("set PROCURAOS_TEST_DATABASE_URL and PROCURAOS_TEST_ADMIN_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("create admin pool: %v", err)
	}
	defer admin.Close()
	appConfig, err := pgxpool.ParseConfig(appURL)
	if err != nil {
		t.Fatalf("parse app URL: %v", err)
	}
	appConfig.MaxConns = 1
	app, err := pgxpool.NewWithConfig(ctx, appConfig)
	if err != nil {
		t.Fatalf("create app pool: %v", err)
	}
	defer app.Close()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	seedUser := func(label string) string {
		t.Helper()
		var id string
		if err := admin.QueryRow(ctx, `INSERT INTO users (email, full_name) VALUES ($1, $2) RETURNING id::text`,
			label+"-"+suffix+"@example.test", label).Scan(&id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		return id
	}
	actorID, otherID := seedUser("supplier-contact-actor"), seedUser("supplier-contact-other")
	officerID := seedUser("supplier-contact-officer")
	var orgID, otherOrgID string
	if err := admin.QueryRow(ctx, `INSERT INTO organizations (name, slug, created_by) VALUES ('Contact Test', $1, $2::uuid) RETURNING id::text`,
		"contact-test-"+suffix, actorID).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := admin.QueryRow(ctx, `INSERT INTO organizations (name, slug, created_by) VALUES ('Other Contact Test', $1, $2::uuid) RETURNING id::text`,
		"other-contact-test-"+suffix, otherID).Scan(&otherOrgID); err != nil {
		t.Fatalf("seed other org: %v", err)
	}

	memberships := []struct {
		org  string
		user string
	}{
		{org: orgID, user: actorID},
		{org: otherOrgID, user: otherID},
	}
	for _, membership := range memberships {
		if _, err := admin.Exec(ctx, `INSERT INTO organization_memberships (organization_id, user_id, role, status) VALUES ($1::uuid, $2::uuid, 'owner', 'active')`, membership.org, membership.user); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO organization_memberships (organization_id, user_id, role, status) VALUES ($1::uuid, $2::uuid, 'procurement_officer', 'active')`, orgID, officerID); err != nil {
		t.Fatalf("seed procurement officer membership: %v", err)
	}
	var supplierID, otherSupplierID string
	if err := admin.QueryRow(ctx, `INSERT INTO suppliers (organization_id, name, created_by) VALUES ($1::uuid, 'Local Supplier', $2::uuid) RETURNING id::text`, orgID, actorID).Scan(&supplierID); err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := admin.QueryRow(ctx, `INSERT INTO suppliers (organization_id, name, created_by) VALUES ($1::uuid, 'Other Supplier', $2::uuid) RETURNING id::text`, otherOrgID, otherID).Scan(&otherSupplierID); err != nil {
		t.Fatalf("seed other supplier: %v", err)
	}
	defer func() {
		_, _ = admin.Exec(context.Background(), `DELETE FROM organizations WHERE id IN ($1::uuid, $2::uuid)`, orgID, otherOrgID)
		_, _ = admin.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1::uuid, $2::uuid, $3::uuid)`, actorID, otherID, officerID)
	}()

	// Exercise supplier creation, listing, updating and audit writes through the
	// restricted application role before testing the contact lifecycle.
	createdSupplier, err := supplier.Create(ctx, app, supplier.CreateInput{
		ActorUserID: actorID, OrganizationID: orgID,
		Name: "Integration Supplier", Email: "vendor@example.test",
		Website: "https://vendor.example.test",
	})
	if err != nil {
		t.Fatalf("create supplier through app role: %v", err)
	}
	if createdSupplier.ID == "" || createdSupplier.Status != "pending" {
		t.Fatalf("unexpected created supplier: %#v", createdSupplier)
	}
	suppliers, err := supplier.List(ctx, app, actorID, orgID)
	if err != nil {
		t.Fatalf("list suppliers through app role: %v", err)
	}
	foundCreatedSupplier := false
	for _, item := range suppliers {
		if item.ID == createdSupplier.ID {
			foundCreatedSupplier = true
		}
	}
	if !foundCreatedSupplier {
		t.Fatalf("created supplier %q missing from tenant list", createdSupplier.ID)
	}
	_, err = supplier.Update(ctx, app, supplier.UpdateInput{
		ActorUserID: officerID, OrganizationID: orgID, SupplierID: createdSupplier.ID,
		Name: "Unauthorized Status Change", Email: "vendor@example.test",
		Website: "https://vendor.example.test", Status: "active",
	})
	if err != supplier.ErrSupplierStatusForbidden {
		t.Fatalf("procurement officer status update error = %v, want ErrSupplierStatusForbidden", err)
	}

	updatedSupplier, err := supplier.Update(ctx, app, supplier.UpdateInput{
		ActorUserID: actorID, OrganizationID: orgID, SupplierID: createdSupplier.ID,
		Name: "Updated Integration Supplier", Email: "updated-vendor@example.test",
		Website: "https://vendor.example.test", Status: "active",
	})
	if err != nil {
		t.Fatalf("update supplier through app role: %v", err)
	}
	if updatedSupplier.Name != "Updated Integration Supplier" ||
		updatedSupplier.Email != "updated-vendor@example.test" || updatedSupplier.Status != "active" {
		t.Fatalf("unexpected updated supplier: %#v", updatedSupplier)
	}
	var supplierAuditCount int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE organization_id = $1::uuid AND entity_id = $2::uuid
		AND action IN ('supplier.created', 'supplier.updated')`,
		orgID, createdSupplier.ID).Scan(&supplierAuditCount); err != nil {
		t.Fatalf("query supplier audit events: %v", err)
	}
	if supplierAuditCount != 2 {
		t.Fatalf("supplier audit event count = %d, want 2", supplierAuditCount)
	}

	// Supplier document metadata and verification remain tenant-scoped.
	documentHash := make([]byte, 32)
	for i := range documentHash {
		documentHash[i] = byte(i + 1)
	}
	objectKey, err := supplier.NewDocumentObjectKey(orgID, createdSupplier.ID)
	if err != nil {
		t.Fatalf("generate supplier document object key: %v", err)
	}
	doc, err := supplier.RegisterDocument(ctx, app, supplier.RegisterDocumentInput{
		ActorUserID: actorID, OrganizationID: orgID, SupplierID: createdSupplier.ID,
		DocumentType: "registration", FileName: "registration.pdf", ContentType: "application/pdf",
		ByteSize: 1024, SHA256: documentHash, ObjectKey: objectKey,
	})
	if err != nil {
		t.Fatalf("register supplier document: %v", err)
	}
	if doc.ID == "" || doc.Status != "pending" {
		t.Fatalf("unexpected supplier document: %#v", doc)
	}
	if err := supplier.VerifyDocument(ctx, app, supplier.VerifyDocumentInput{ActorUserID: officerID, OrganizationID: orgID, SupplierID: createdSupplier.ID, DocumentID: doc.ID, Status: "verified"}); err != supplier.ErrDocumentForbidden {
		t.Fatalf("officer document verification error = %v, want ErrDocumentForbidden", err)
	}
	if err := supplier.VerifyDocument(ctx, app, supplier.VerifyDocumentInput{ActorUserID: actorID, OrganizationID: orgID, SupplierID: createdSupplier.ID, DocumentID: doc.ID, Status: "verified", Note: "Registration checked"}); err != nil {
		t.Fatalf("owner document verification: %v", err)
	}
	documents, err := supplier.ListDocuments(ctx, app, actorID, orgID, createdSupplier.ID)
	if err != nil {
		t.Fatalf("list supplier documents: %v", err)
	}
	if len(documents) != 1 || documents[0].ID != doc.ID || documents[0].Status != "verified" {
		t.Fatalf("unexpected supplier documents: %#v", documents)
	}
	if _, err := supplier.ListDocuments(ctx, app, actorID, otherOrgID, otherSupplierID); err != tenantdb.ErrOrganizationAccessDenied {
		t.Fatalf("cross-tenant document list error = %v, want organization access denied", err)
	}
	var documentAuditCount int
	if err := admin.QueryRow(ctx, "SELECT count(*) FROM audit_events WHERE organization_id=$1::uuid AND entity_id=$2::uuid AND action IN ('supplier.document.registered','supplier.document.verified')", orgID, doc.ID).Scan(&documentAuditCount); err != nil {
		t.Fatalf("query supplier document audit events: %v", err)
	}
	if documentAuditCount != 2 {
		t.Fatalf("supplier document audit count = %d, want 2", documentAuditCount)
	}

	created, err := supplier.CreateContact(ctx, app, supplier.CreateContactInput{
		ActorUserID:    actorID,
		OrganizationID: orgID,
		SupplierID:     supplierID,
		Name:           "Primary Contact",
		Email:          "primary@example.test",
		IsPrimary:      true,
	})
	if err != nil {
		t.Fatalf("create contact: %v", err)
	}
	if created.ID == "" || created.SupplierID != supplierID || !created.IsPrimary {
		t.Fatalf("unexpected created contact: %#v", created)
	}

	_, err = supplier.CreateContact(ctx, app, supplier.CreateContactInput{
		ActorUserID: actorID, OrganizationID: orgID, SupplierID: supplierID,
		Name: "Second Primary", IsPrimary: true,
	})
	if err != supplier.ErrPrimaryContactExists {
		t.Fatalf("duplicate primary contact error = %v, want ErrPrimaryContactExists", err)
	}

	contacts, err := supplier.ListContacts(ctx, app, actorID, orgID, supplierID)
	if err != nil {
		t.Fatalf("list contacts: %v", err)
	}
	if len(contacts) != 1 || contacts[0].ID != created.ID {
		t.Fatalf("expected only created contact, got %#v", contacts)
	}

	_, err = supplier.ListContacts(ctx, app, actorID, otherOrgID, otherSupplierID)
	if err != tenantdb.ErrOrganizationAccessDenied {
		t.Fatalf("cross-tenant list error = %v, want organization access denied", err)
	}

	updated, err := supplier.UpdateContact(ctx, app, supplier.UpdateContactInput{
		ActorUserID: actorID, OrganizationID: orgID, SupplierID: supplierID, ContactID: created.ID,
		Name: "Updated Contact", Email: "updated@example.test", IsPrimary: true,
	})
	if err != nil {
		t.Fatalf("update contact: %v", err)
	}
	if updated.Name != "Updated Contact" || updated.Email != "updated@example.test" {
		t.Fatalf("unexpected updated contact: %#v", updated)
	}
	if err := supplier.DeleteContact(ctx, app, actorID, orgID, supplierID, created.ID); err != nil {
		t.Fatalf("delete contact: %v", err)
	}
	contacts, err = supplier.ListContacts(ctx, app, actorID, orgID, supplierID)
	if err != nil {
		t.Fatalf("list contacts after delete: %v", err)
	}
	if len(contacts) != 0 {
		t.Fatalf("expected no contacts after deletion, got %#v", contacts)
	}

	var auditCount int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE organization_id = $1::uuid AND entity_id = $2::uuid AND action IN ('supplier.contact.created', 'supplier.contact.updated', 'supplier.contact.deleted')`, orgID, created.ID).Scan(&auditCount); err != nil {
		t.Fatalf("query audit events: %v", err)
	}
	if auditCount != 3 {
		t.Fatalf("audit event count = %d, want 3", auditCount)
	}
}
