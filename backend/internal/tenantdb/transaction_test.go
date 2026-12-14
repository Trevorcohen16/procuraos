package tenantdb

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWithTransactionValidatesInputsBeforeOpeningTransaction(t *testing.T) {
	tests := []struct {
		name      string
		pool      *pgxpool.Pool
		tenant    Context
		operation func(pgx.Tx) error
		wantErr   error
	}{
		{
			name:    "nil pool",
			wantErr: ErrNilPool,
		},
		{
			name:    "missing user",
			pool:    &pgxpool.Pool{},
			tenant:  Context{OrganizationID: "org-id"},
			wantErr: ErrMissingUserID,
		},
		{
			name:    "missing organization",
			pool:    &pgxpool.Pool{},
			tenant:  Context{UserID: "user-id"},
			wantErr: ErrMissingOrganizationID,
		},
		{
			name:      "nil operation",
			pool:      &pgxpool.Pool{},
			tenant:    Context{UserID: "user-id", OrganizationID: "org-id"},
			wantErr:   ErrNilOperation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WithTransaction(context.Background(), tt.pool, tt.tenant, tt.operation)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestWithTransactionRejectsWhitespaceOnlyIdentifiers(t *testing.T) {
	pool := &pgxpool.Pool{}
	operation := func(pgx.Tx) error { return nil }

	err := WithTransaction(
		context.Background(),
		pool,
		Context{UserID: "  ", OrganizationID: "org-id"},
		operation,
	)
	if !errors.Is(err, ErrMissingUserID) {
		t.Fatalf("expected missing user error, got %v", err)
	}

	err = WithTransaction(
		context.Background(),
		pool,
		Context{UserID: "user-id", OrganizationID: "\t"},
		operation,
	)
	if !errors.Is(err, ErrMissingOrganizationID) {
		t.Fatalf("expected missing organization error, got %v", err)
	}
}
