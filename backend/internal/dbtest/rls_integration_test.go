package dbtest

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTenantIsolationAndTransactionLocalContext(t *testing.T) {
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
	appConfig.MaxConns = 1 // Exercise reuse of the same pooled connection.
	app, err := pgxpool.NewWithConfig(ctx, appConfig)
	if err != nil {
		t.Fatalf("create application pool: %v", err)
	}
	defer app.Close()

	if err := app.Ping(ctx); err != nil {
		t.Fatalf("application database connection: %v", err)
	}

	var userA, userB, orgA, orgB, supplierA, supplierB string
	err = admin.QueryRow(ctx, `
		INSERT INTO users (email, full_name) VALUES
			($1, 'Tenant A User'), ($2, 'Tenant B User')
		RETURNING id::text, (SELECT id::text FROM users WHERE email = $2)
	`, fmt.Sprintf("tenant-a-%d@example.test", time.Now().UnixNano()),
		fmt.Sprintf("tenant-b-%d@example.test", time.Now().UnixNano())).Scan(&userA, &userB)
	if err != nil {
		t.Fatalf("seed users: %v", err)
	}

	err = admin.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, created_by) VALUES
			('Tenant A', $1, $2::uuid)
		RETURNING id::text
	`, fmt.Sprintf("tenant-a-%d", time.Now().UnixNano()), userA).Scan(&orgA)
	if err != nil {
		t.Fatalf("seed organization A: %v", err)
	}
	err = admin.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, created_by) VALUES
			('Tenant B', $1, $2::uuid)
		RETURNING id::text
	`, fmt.Sprintf("tenant-b-%d", time.Now().UnixNano()), userB).Scan(&orgB)
	if err != nil {
		t.Fatalf("seed organization B: %v", err)
	}

	for _, membership := range []struct{ org, user string }{{orgA, userA}, {orgB, userB}} {
		_, err = admin.Exec(ctx, `
			INSERT INTO organization_memberships (organization_id, user_id, role)
			VALUES ($1::uuid, $2::uuid, 'owner')
		`, membership.org, membership.user)
		if err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}

	err = admin.QueryRow(ctx, `
		INSERT INTO suppliers (organization_id, name, created_by) VALUES
			($1::uuid, 'Supplier A', $2::uuid)
		RETURNING id::text
	`, orgA, userA).Scan(&supplierA)
	if err != nil {
		t.Fatalf("seed supplier A: %v", err)
	}
	err = admin.QueryRow(ctx, `
		INSERT INTO suppliers (organization_id, name, created_by) VALUES
			($1::uuid, 'Supplier B', $2::uuid)
		RETURNING id::text
	`, orgB, userB).Scan(&supplierB)
	if err != nil {
		t.Fatalf("seed supplier B: %v", err)
	}

	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), `DELETE FROM organizations WHERE id IN ($1::uuid, $2::uuid)`, orgA, orgB)
		_, _ = admin.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1::uuid, $2::uuid)`, userA, userB)
	})

	assertVisibleSupplier := func(orgID, userID, expectedID string) {
		t.Helper()
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tenant transaction: %v", err)
		}
		defer tx.Rollback(ctx)

		if _, err := tx.Exec(ctx, `
			SELECT set_config('app.user_id', $1, true),
			       set_config('app.org_id', $2, true)
		`, userID, orgID); err != nil {
			t.Fatalf("set transaction tenant context: %v", err)
		}

		rows, err := tx.Query(ctx, `SELECT id::text FROM suppliers ORDER BY name`)
		if err != nil {
			t.Fatalf("query tenant suppliers: %v", err)
		}
		defer rows.Close()

		var found []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatalf("scan supplier: %v", err)
			}
			found = append(found, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("iterate suppliers: %v", err)
		}
		if len(found) != 1 || found[0] != expectedID {
			t.Fatalf("tenant %s expected only supplier %s, got %v", orgID, expectedID, found)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit tenant transaction: %v", err)
		}
	}

	assertVisibleSupplier(orgA, userA, supplierA)

	// RLS must also prevent a tenant from writing rows for another tenant.
	writeTx, err := app.Begin(ctx)
	if err != nil { t.Fatalf("begin cross-tenant write test: %v", err) }
	_, err = writeTx.Exec(ctx, `SELECT set_config('app.user_id', $1, true), set_config('app.org_id', $2, true)`, userA, orgA)
	if err != nil { t.Fatalf("set cross-tenant write context: %v", err) }
	_, err = writeTx.Exec(ctx, `INSERT INTO suppliers (organization_id, name, created_by) VALUES ($1::uuid, 'Unauthorized supplier', $2::uuid)`, orgB, userA)
	if err == nil { t.Fatal("expected RLS to reject a cross-tenant supplier insert") }
	_ = writeTx.Rollback(ctx)

	// RLS must also prevent a tenant from writing rows for another tenant.
	writeTx, err := app.Begin(ctx)
	if err != nil {
		t.Fatalf("begin cross-tenant write test: %v", err)
	}
	_, err = writeTx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', $2, true)
	`, userA, orgA)
	if err != nil {
		t.Fatalf("set cross-tenant write context: %v", err)
	}
	_, err = writeTx.Exec(ctx, `
		INSERT INTO suppliers (organization_id, name, created_by)
		VALUES ($1::uuid, 'Unauthorized supplier', $2::uuid)
	`, orgB, userA)
	if err == nil {
		t.Fatal("expected RLS to reject a cross-tenant supplier insert")
	}
	_ = writeTx.Rollback(ctx)

	// The transaction-local context must disappear when the pooled connection
	// returns to the pool; otherwise the next request could inherit Tenant A.
	var leakedOrg *string
	if err := app.QueryRow(ctx, `SELECT app_current_org_id()::text`).Scan(&leakedOrg); err != nil {
		t.Fatalf("check context after commit: %v", err)
	}
	if leakedOrg != nil {
		t.Fatalf("tenant context leaked across transactions: %v", *leakedOrg)
	}

	assertVisibleSupplier(orgB, userB, supplierB)

	// The runtime role has no UPDATE or DELETE grants on the audit table.
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatalf("begin audit permission test: %v", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', $2, true)
	`, userA, orgA); err != nil {
		t.Fatalf("set audit test context: %v", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_events (organization_id, action, entity_type) VALUES ($1::uuid, 'test', 'supplier')`, orgA)
	if err != nil {
		t.Fatalf("runtime role should be able to append audit events: %v", err)
	}
	_, err = tx.Exec(ctx, `UPDATE audit_events SET action = 'tampered' WHERE organization_id = $1::uuid`, orgA)
	if err == nil {
		t.Fatal("expected runtime role UPDATE on audit_events to be denied")
	}
}
