package organization

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreateInvitationValidatesBeforeDatabaseUse(t *testing.T) {
	pool := &pgxpool.Pool{}
	tests := []struct {
		name  string
		input CreateInvitationInput
		want  error
	}{
		{name: "missing actor", input: CreateInvitationInput{OrganizationID: "org", Email: "user@example.com", Role: "requester"}, want: ErrMissingUserID},
		{name: "invalid email", input: CreateInvitationInput{ActorUserID: "actor", OrganizationID: "org", Email: "not-an-email", Role: "requester"}},
		{name: "owner role cannot be invited", input: CreateInvitationInput{ActorUserID: "actor", OrganizationID: "org", Email: "user@example.com", Role: "owner"}, want: ErrInvalidInviteRole},
		{name: "unknown role rejected", input: CreateInvitationInput{ActorUserID: "actor", OrganizationID: "org", Email: "user@example.com", Role: "superuser"}, want: ErrInvalidInviteRole},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CreateInvitation(context.Background(), pool, tt.input)
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}
			if tt.want == nil && err == nil {
				t.Fatal("expected invalid input to be rejected")
			}
		})
	}
}

func TestAcceptInvitationRequiresAuthenticatedUser(t *testing.T) {
	_, err := AcceptInvitation(context.Background(), &pgxpool.Pool{}, "", "token")
	if !errors.Is(err, ErrMissingUserID) {
		t.Fatalf("expected missing user error, got %v", err)
	}
}
