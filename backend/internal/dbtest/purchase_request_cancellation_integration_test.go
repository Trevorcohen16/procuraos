package dbtest

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/procurement"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPurchaseRequestCancellationIsRequesterOwnedAndAudited(t *testing.T) {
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
	requesterID, otherID := seedUser("request-cancel-requester"), seedUser("request-cancel-other")
	var orgID string
	if err := admin.QueryRow(ctx, `INSERT INTO organizations (name, slug, created_by) VALUES ('Request Cancel Test', $1, $2::uuid) RETURNING id::text`,
		"request-cancel-"+suffix, requesterID).Scan(&orgID); err != nil {
		t.Fatalf("seed organization: %v", err)
	}
	for _, userID := range []string{requesterID, otherID} {
		if _, err := admin.Exec(ctx, `INSERT INTO organization_memberships (organization_id, user_id, role, status) VALUES ($1::uuid, $2::uuid, 'requester', 'active')`, orgID, userID); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}
	defer func() {
		_, _ = admin.Exec(context.Background(), `DELETE FROM organizations WHERE id = $1::uuid`, orgID)
		_, _ = admin.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1::uuid, $2::uuid)`, requesterID, otherID)
	}()

	request, err := procurement.Create(ctx, app, procurement.CreateInput{
		ActorUserID: requesterID, OrganizationID: orgID,
		Title: "Cancel integration request", CurrencyCode: "UGX",
		Items: []procurement.ItemInput{{Description: "Office supplies", Quantity: "2", UnitPriceMinor: 150000}},
	})
	if err != nil {
		t.Fatalf("create purchase request: %v", err)
	}
	if err := procurement.Submit(ctx, app, requesterID, orgID, request.ID); err != nil {
		t.Fatalf("submit purchase request: %v", err)
	}
	if err := procurement.Cancel(ctx, app, otherID, orgID, request.ID); err != procurement.ErrRequestNotFound {
		t.Fatalf("other member cancellation error = %v, want not found", err)
	}
	if err := procurement.Cancel(ctx, app, requesterID, orgID, request.ID); err != nil {
		t.Fatalf("requester cancellation: %v", err)
	}
	if err := procurement.Cancel(ctx, app, requesterID, orgID, request.ID); err != procurement.ErrRequestState {
		t.Fatalf("repeat cancellation error = %v, want invalid state", err)
	}

	var status string
	if err := admin.QueryRow(ctx, `SELECT status FROM purchase_requests WHERE id = $1::uuid AND organization_id = $2::uuid`, request.ID, orgID).Scan(&status); err != nil {
		t.Fatalf("read cancelled request: %v", err)
	}
	if status != "cancelled" {
		t.Fatalf("purchase request status = %q, want cancelled", status)
	}
	var auditCount int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE organization_id = $1::uuid AND entity_id = $2::uuid AND action = 'purchase_request.cancelled'`, orgID, request.ID).Scan(&auditCount); err != nil {
		t.Fatalf("read cancellation audit event: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("cancellation audit count = %d, want 1", auditCount)
	}
}
