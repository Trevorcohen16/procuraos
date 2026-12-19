package tenantdb

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWithVerifiedOrganizationTransactionValidatesBeforeDatabaseAccess(t *testing.T) {
	operation := func(pgx.Tx) error { return nil }

	tests := []struct {
		name      string
		pool      *pgxpool.Pool
		userID    string
		orgID     string
		operation func(pgx.Tx) error
		wantErr   error
	}{
		{
			name:      "nil pool",
			userID:    "user-id",
			orgID:     "organization-id",
			operation: operation,
			wantErr:   ErrNilPool,
		},
		{
			name:      "missing user",
			pool:      &pgxpool.Pool{},
			orgID:     "organization-id",
			operation: operation,
			wantErr:   ErrMissingUserID,
		},
		{
			name:      "missing organization",
			pool:      &pgxpool.Pool{},
			userID:    "user-id",
			operation: operation,
			wantErr:   ErrMissingOrganizationID,
		},
		{
			name:    "nil operation",
			pool:    &pgxpool.Pool{},
			userID:  "user-id",
			orgID:   "organization-id",
			wantErr: ErrNilOperation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WithVerifiedOrganizationTransaction(
				context.Background(), tt.pool, tt.userID, tt.orgID, tt.operation,
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}
