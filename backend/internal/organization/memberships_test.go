package organization

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestUpdateMembershipValidatesBeforeDatabaseUse(t *testing.T) {
	pool := &pgxpool.Pool{}
	tests := []struct {
		name  string
		input UpdateMembershipInput
		want  error
	}{
		{name: "missing actor", input: UpdateMembershipInput{OrganizationID: "org", MemberUserID: "member", Role: "requester"}, want: ErrMissingUserID},
		{name: "missing target", input: UpdateMembershipInput{ActorUserID: "actor", OrganizationID: "org", Role: "requester"}, want: ErrInvalidMembershipChange},
		{name: "empty change", input: UpdateMembershipInput{ActorUserID: "actor", OrganizationID: "org", MemberUserID: "member"}, want: ErrInvalidMembershipChange},
		{name: "owner assignment is prohibited", input: UpdateMembershipInput{ActorUserID: "actor", OrganizationID: "org", MemberUserID: "member", Role: "owner"}, want: ErrInvalidMembershipChange},
		{name: "unknown role is prohibited", input: UpdateMembershipInput{ActorUserID: "actor", OrganizationID: "org", MemberUserID: "member", Role: "superuser"}, want: ErrInvalidMembershipChange},
		{name: "invited is not a valid status", input: UpdateMembershipInput{ActorUserID: "actor", OrganizationID: "org", MemberUserID: "member", Status: "invited"}, want: ErrInvalidMembershipChange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := UpdateMembership(context.Background(), pool, tt.input)
			if !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}
		})
	}
}

func TestListMembershipsValidatesBeforeDatabaseUse(t *testing.T) {
	pool := &pgxpool.Pool{}
	tests := []struct {
		name    string
		pool    *pgxpool.Pool
		actorID string
		orgID   string
		want    error
	}{
		{name: "nil pool", actorID: "actor", orgID: "org", want: errors.New("organization database pool is nil")},
		{name: "missing actor", pool: pool, orgID: "org", want: ErrMissingUserID},
		{name: "missing organization", pool: pool, actorID: "actor", want: ErrInvalidMembershipChange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ListMemberships(context.Background(), tt.pool, tt.actorID, tt.orgID)
			if err == nil || err.Error() != tt.want.Error() {
				t.Fatalf("expected error %v, got %v", tt.want, err)
			}
		})
	}
}
