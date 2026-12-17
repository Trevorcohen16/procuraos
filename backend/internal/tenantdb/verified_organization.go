package tenantdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrOrganizationAccessDenied = errors.New("user is not an active member of this organization")

// WithVerifiedOrganizationTransaction applies transaction-local RLS context,
// proves that the authenticated user has an active membership in the selected
// organization, and only then executes tenant-scoped work.
//
// userID must come from the verified server-side session. organizationID may
// come from a route parameter or selector, but is never trusted as authorization.
func WithVerifiedOrganizationTransaction(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID string,
	organizationID string,
	operation func(pgx.Tx) error,
) error {
	if operation == nil {
		return ErrNilOperation
	}

	return WithTransaction(ctx, pool, Context{
		UserID:         userID,
		OrganizationID: organizationID,
	}, func(tx pgx.Tx) error {
		var exists bool
		err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM organization_memberships
				WHERE organization_id = $1::uuid
				  AND user_id = $2::uuid
				  AND status = 'active'
			)
		`, organizationID, userID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("verify active organization membership: %w", err)
		}
		if !exists {
			return ErrOrganizationAccessDenied
		}
		return operation(tx)
	})
}
