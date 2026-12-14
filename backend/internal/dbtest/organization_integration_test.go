package dbtest

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Trevorcohen16/procuraos/backend/internal/organization"
)

func TestOrganizationBootstrapCreatesOwnerAndAuditAtomically(t *testing.T) {
	appURL := os.Getenv("PROCURAOS_TEST_DATABASE_URL")
	adminURL := os.Getenv("PROCURAOS_TEST_ADMIN_URL")
	if appURL == "" || adminURL == "" {
		t.Skip("set PROCURAOS_TEST_DATABASE_URL and PROCURAOS_TEST_ADMIN_URL to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("create admin pool: %v", err)
	}
	defer admin.Close()

	app, err := pgxpool.New(ctx, appURL)
	if err != nil {
		t.Fatalf("create application pool: %v", err)
	}
	defer app.Close()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var userID string
	err = admin.QueryRow(ctx,
		`INSERT INTO users (email, full_name) VALUES ($1, 'Organization Owner') RETURNING id::text`,
		"organization-owner-"+suffix+"@example.test",
	).Scan(&userID)
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}
	var createdOrgID string
	defer func() {
		if createdOrgID != "" {
			_, _ = admin.Exec(context.Background(), `DELETE FROM organizations WHERE id = $1::uuid`, createdOrgID)
		}
		_, _ = admin.Exec(context.Background(), `DELETE FROM users WHERE id = $1::uuid`, userID)
	}()

	name := "Integration Organization " + suffix
	created, err := organization.Create(ctx, app, organization.CreateInput{
		UserID:          userID,
		Name:            name,
		CountryCode:     "UG",
		DefaultCurrency: "UGX",
	})
	if err != nil {
		t.Fatalf("create organization through runtime role: %v", err)
	}
	createdOrgID = created.ID
	if created.Role != "owner" {
		t.Fatalf("expected creator role owner, got %q", created.Role)
	}

	var role, status string
	err = admin.QueryRow(ctx, `
		SELECT role, status
		FROM organization_memberships
		WHERE organization_id = $1::uuid AND user_id = $2::uuid
	`, created.ID, userID).Scan(&role, &status)
	if err != nil {
		t.Fatalf("verify initial owner membership: %v", err)
	}
	if role != "owner" || status != "active" {
		t.Fatalf("expected active owner membership, got role=%q status=%q", role, status)
	}

	var auditCount int
	err = admin.QueryRow(ctx, `
		SELECT count(*)
		FROM audit_events
		WHERE organization_id = $1::uuid
		  AND actor_user_id = $2::uuid
		  AND action = 'organization.created'
	`, created.ID, userID).Scan(&auditCount)
	if err != nil {
		t.Fatalf("verify organization audit event: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("expected one organization creation audit event, got %d", auditCount)
	}

	// A duplicate slug must fail without creating a second organization or
	// leaving a partial owner membership/audit record behind.
	if _, err := organization.Create(ctx, app, organization.CreateInput{
		UserID: userID,
		Name:   name,
	}); err == nil {
		t.Fatal("expected duplicate organization slug to fail")
	}

	var duplicateCount int
	err = admin.QueryRow(ctx,
		`SELECT count(*) FROM organizations WHERE slug = $1`,
		created.Slug,
	).Scan(&duplicateCount)
	if err != nil {
		t.Fatalf("verify duplicate rollback: %v", err)
	}
	if duplicateCount != 1 {
		t.Fatalf("expected exactly one organization after duplicate attempt, got %d", duplicateCount)
	}
}
