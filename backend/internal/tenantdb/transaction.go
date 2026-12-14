// Package tenantdb provides transaction helpers that apply PostgreSQL tenant
// context safely when using pooled connections.
package tenantdb

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrMissingUserID         = errors.New("tenant database context requires a user ID")
	ErrMissingOrganizationID = errors.New("tenant database context requires an organization ID")
	ErrNilPool               = errors.New("tenant database context requires a database pool")
	ErrNilOperation          = errors.New("tenant database context requires a transaction operation")
)

// Context identifies the authenticated user and the organization selected
// for the current request. These values must come from verified server-side
// authentication and membership checks, never directly from request JSON.
type Context struct {
	UserID         string
	OrganizationID string
}

// WithTransaction begins a transaction, installs transaction-local PostgreSQL
// RLS settings, executes operation, and commits only when operation succeeds.
// The deferred rollback also protects the pool if the operation returns early.
func WithTransaction(
	ctx context.Context,
	pool *pgxpool.Pool,
	tenant Context,
	operation func(pgx.Tx) error,
) error {
	if pool == nil {
		return ErrNilPool
	}
	if strings.TrimSpace(tenant.UserID) == "" {
		return ErrMissingUserID
	}
	if strings.TrimSpace(tenant.OrganizationID) == "" {
		return ErrMissingOrganizationID
	}
	if operation == nil {
		return ErrNilOperation
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, err = tx.Exec(ctx, `
		SELECT
			set_config('app.user_id', $1, true),
			set_config('app.org_id', $2, true)
	`, tenant.UserID, tenant.OrganizationID)
	if err != nil {
		return err
	}

	if err := operation(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
