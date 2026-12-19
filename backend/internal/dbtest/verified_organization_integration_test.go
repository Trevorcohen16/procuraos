package dbtest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestVerifiedOrganizationTransactionRequiresActiveMembership(t *testing.T) {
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

	appConfig, err := pgxpool.ParseConfig(appURL)
	if err != nil {
		t.Fatalf("parse application database URL: %v", err)
	}
	appConfig.MaxConns = 1
	app, err := pgxpool.NewWithConfig(ctx, appConfig)
	if err != nil {
		t.Fatalf("create application pool: %v", err)
	}
	defer app.Close()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	seedUser := func(label string) string {
		t.Helper()
		var id string
		err := admin.QueryRow(ctx,
			`INSERT INTO users (email, full_name) VALUES ($1, $2) RETURNING id::text`,
			label+"-"+suffix+"@example.test", label,
		).Scan(&id)
		if err != nil {
			t.Fatalf("seed %s: %v", label, err)
		}
		return id
	}

	activeUser := seedUser("verified-active")
	suspendedUser := seedUser("verified-suspended")
	otherUser := seedUser("verified-other")

	var activeOrg, otherOrg string
	if err := admin.QueryRow(ctx,
		`INSERT INTO organizations (name, slug, created_by) VALUES ('Verified Active', $1, $2::uuid) RETURNING id::text`,
		"verified-active-"+suffix, activeUser,
	).Scan(&activeOrg); err != nil {
		t.Fatalf("seed active organization: %v", err)
	}
	if err := admin.QueryRow(ctx,
		`INSERT INTO organizations (name, slug, created_by) VALUES ('Verified Other', $1, $2::uuid) RETURNING id::text`,
		"verified-other-"+suffix, otherUser,
	).Scan(&otherOrg); err != nil {
		t.Fatalf("seed other organization: %v", err)
	}

	for _, membership := range []struct {
		org, user, role, status string
	}{
		{activeOrg, activeUser, "owner", "active"},
		{activeOrg, suspendedUser, "requester", "suspended"},
		{otherOrg, otherUser, "owner", "active"},
	} {
		if _, err := admin.Exec(ctx, `
			INSERT INTO organization_memberships (organization_id, user_id, role, status)
			VALUES ($1::uuid, $2::uuid, $3, $4)
		`, membership.org, membership.user, membership.role, membership.status); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}

	defer func() {
		_, _ = admin.Exec(context.Background(),
			`DELETE FROM organizations WHERE id IN ($1::uuid, $2::uuid)`, activeOrg, otherOrg)
		_, _ = admin.Exec(context.Background(),
			`DELETE FROM users WHERE id IN ($1::uuid, $2::uuid, $3::uuid)`,
			activeUser, suspendedUser, otherUser)
	}()

	called := false
	operation := func() func(pgx.Tx) error {
		return func(_ pgx.Tx) error {
			called = true
			return nil
		}
	}

	called = false
	if err := tenantdb.WithVerifiedOrganizationTransaction(ctx, app, activeUser, activeOrg, operation()); err != nil {
		t.Fatalf("active member should be allowed: %v", err)
	}
	if !called {
		t.Fatal("tenant operation was not executed for an active member")
	}

	for _, tc := range []struct {
		name, userID, orgID string
	}{
		{"cross-tenant user", activeUser, otherOrg},
		{"suspended member", suspendedUser, activeOrg},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called = false
			err := tenantdb.WithVerifiedOrganizationTransaction(ctx, app, tc.userID, tc.orgID, operation())
			if !errors.Is(err, tenantdb.ErrOrganizationAccessDenied) {
				t.Fatalf("expected organization access denial, got %v", err)
			}
			if called {
				t.Fatal("tenant operation ran without an active organization membership")
			}
		})
	}
}
