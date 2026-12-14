package organization

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListForUser returns active organizations for a verified user. It deliberately
// runs without an organization context because this is the organization
// selection step that happens before a tenant has been selected.
func ListForUser(ctx context.Context, pool *pgxpool.Pool, userID string) ([]Organization, error) {
	if pool == nil {
		return nil, errors.New("organization database pool is nil")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, ErrMissingUserID
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("begin organization listing: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', '', true)
	`, userID); err != nil {
		return nil, fmt.Errorf("set organization listing context: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT o.id::text, o.name, o.slug, o.legal_name, o.country_code,
		       o.default_currency, m.role
		FROM organizations o
		INNER JOIN organization_memberships m
			ON m.organization_id = o.id
		WHERE m.user_id = $1::uuid
		  AND m.status = 'active'
		ORDER BY o.name ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list user organizations: %w", err)
	}
	defer rows.Close()

	organizations := make([]Organization, 0)
	for rows.Next() {
		var item Organization
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Slug, &item.LegalName,
			&item.CountryCode, &item.DefaultCurrency, &item.Role,
		); err != nil {
			return nil, fmt.Errorf("scan organization membership: %w", err)
		}
		organizations = append(organizations, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization memberships: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit organization listing: %w", err)
	}
	return organizations, nil
}
