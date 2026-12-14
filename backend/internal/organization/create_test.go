package organization

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "  Acme Procurement Ltd. ", want: "acme-procurement-ltd"},
		{input: "East Africa / Operations", want: "east-africa-operations"},
		{input: "---", want: ""},
	}
	for _, tt := range tests {
		if got := slugify(tt.input); got != tt.want {
			t.Errorf("slugify(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCreateValidatesInputBeforeDatabaseUse(t *testing.T) {
	pool := &pgxpool.Pool{}
	tests := []struct {
		name    string
		input   CreateInput
		wantErr error
	}{
		{name: "missing authenticated user", input: CreateInput{Name: "Acme"}, wantErr: ErrMissingUserID},
		{name: "missing name", input: CreateInput{UserID: "user-id"}, wantErr: ErrMissingName},
		{name: "name has no slug characters", input: CreateInput{UserID: "user-id", Name: "---"}, wantErr: ErrInvalidSlug},
		{name: "invalid currency", input: CreateInput{UserID: "user-id", Name: "Acme", DefaultCurrency: "US"}, wantErr: ErrInvalidCurrency},
		{name: "invalid country", input: CreateInput{UserID: "user-id", Name: "Acme", CountryCode: "UGA"}, wantErr: ErrInvalidCountry},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Create(context.Background(), pool, tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}
