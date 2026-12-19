package organization

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
)

var (
	ErrMembershipForbidden     = errors.New("you are not allowed to manage this membership")
	ErrMembershipNotFound      = errors.New("organization membership was not found")
	ErrLastActiveOwner         = errors.New("an organization must retain at least one active owner")
	ErrInvalidMembershipChange = errors.New("a valid role or status change is required")
)

type UpdateMembershipInput struct {
	ActorUserID    string
	OrganizationID string
	MemberUserID   string
	Role           string
	Status         string
}

type Membership struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

var membershipRoles = map[string]struct{}{
	"admin": {}, "procurement_manager": {}, "procurement_officer": {},
	"finance_officer": {}, "manager": {}, "requester": {}, "auditor": {},
}

func UpdateMembership(ctx context.Context, pool *pgxpool.Pool, input UpdateMembershipInput) (Membership, error) {
	var result Membership
	if pool == nil {
		return result, errors.New("organization database pool is nil")
	}
	actorID := strings.TrimSpace(input.ActorUserID)
	orgID := strings.TrimSpace(input.OrganizationID)
	memberID := strings.TrimSpace(input.MemberUserID)
	role := strings.TrimSpace(input.Role)
	status := strings.TrimSpace(input.Status)
	if actorID == "" {
		return result, ErrMissingUserID
	}
	if orgID == "" || memberID == "" || (role == "" && status == "") {
		return result, ErrInvalidMembershipChange
	}
	if role != "" {
		if _, ok := membershipRoles[role]; !ok {
			return result, ErrInvalidMembershipChange
		}
	}
	if status != "" && status != "active" && status != "suspended" {
		return result, ErrInvalidMembershipChange
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin membership update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', $2, true)
	`, actorID, orgID); err != nil {
		return result, fmt.Errorf("set membership tenant context: %w", err)
	}

	// Serialize all owner-affecting changes for this organization. Without this
	// lock, two concurrent requests could each observe two owners and demote one.
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended($1, 0))
	`, orgID); err != nil {
		return result, fmt.Errorf("lock organization membership changes: %w", err)
	}

	var actorRole string
	err = tx.QueryRow(ctx, `
		SELECT role FROM organization_memberships
		WHERE organization_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
	`, orgID, actorID).Scan(&actorRole)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && actorRole != "owner" && actorRole != "admin") {
		return result, ErrMembershipForbidden
	}
	if err != nil {
		return result, fmt.Errorf("verify membership administrator: %w", err)
	}

	var currentRole, currentStatus string
	err = tx.QueryRow(ctx, `
		SELECT role, status FROM organization_memberships
		WHERE organization_id = $1::uuid AND user_id = $2::uuid
		FOR UPDATE
	`, orgID, memberID).Scan(&currentRole, &currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, ErrMembershipNotFound
	}
	if err != nil {
		return result, fmt.Errorf("load target membership: %w", err)
	}

	// Administrators may manage ordinary members, but only owners may change
	// another administrator or an owner. Owner assignment is a separate,
	// explicitly controlled transfer operation and is never available here.
	if actorRole != "owner" && (currentRole == "owner" || currentRole == "admin" || role == "admin") {
		return result, ErrMembershipForbidden
	}
	nextRole, nextStatus := currentRole, currentStatus
	if role != "" {
		nextRole = role
	}
	if status != "" {
		nextStatus = status
	}
	if currentRole == "owner" && currentStatus == "active" &&
		(nextRole != "owner" || nextStatus != "active") {
		var owners int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM organization_memberships
			WHERE organization_id = $1::uuid AND role = 'owner' AND status = 'active'
		`, orgID).Scan(&owners); err != nil {
			return result, fmt.Errorf("count active organization owners: %w", err)
		}
		if owners <= 1 {
			return result, ErrLastActiveOwner
		}
	}

	err = tx.QueryRow(ctx, `
		UPDATE organization_memberships
		SET role = $3, status = $4
		WHERE organization_id = $1::uuid AND user_id = $2::uuid
		RETURNING user_id::text, role, status
	`, orgID, memberID, nextRole, nextStatus).Scan(&result.UserID, &result.Role, &result.Status)
	if err != nil {
		return result, fmt.Errorf("update organization membership: %w", err)
	}

	metadata, _ := json.Marshal(map[string]string{
		"previous_role": currentRole, "role": result.Role,
		"previous_status": currentStatus, "status": result.Status,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
		SELECT $1::uuid, $2::uuid, 'organization.membership_updated',
		       'organization_membership', id, $4::jsonb
		FROM organization_memberships
		WHERE organization_id = $1::uuid AND user_id = $3::uuid
	`, orgID, actorID, memberID, string(metadata)); err != nil {
		return Membership{}, fmt.Errorf("audit membership update: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Membership{}, fmt.Errorf("commit membership update: %w", err)
	}
	return result, nil
}

// ListMemberships returns a bounded list of members for an organization.
// The caller must be an authenticated active member; HTTP authorization
// separately requires the members.read capability.
func ListMemberships(ctx context.Context, pool *pgxpool.Pool, actorID, orgID string) ([]Membership, error) {
	if pool == nil {
		return nil, errors.New("organization database pool is nil")
	}
	actorID, orgID = strings.TrimSpace(actorID), strings.TrimSpace(orgID)
	if actorID == "" {
		return nil, ErrMissingUserID
	}
	if orgID == "" {
		return nil, ErrInvalidMembershipChange
	}

	var result []Membership
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, orgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT user_id::text, role, status
			FROM organization_memberships
			WHERE organization_id = $1::uuid
			ORDER BY created_at ASC, user_id ASC
			LIMIT 200
		`, orgID)
		if err != nil {
			return fmt.Errorf("query organization memberships: %w", err)
		}
		defer rows.Close()
		result = make([]Membership, 0)
		for rows.Next() {
			var item Membership
			if err := rows.Scan(&item.UserID, &item.Role, &item.Status); err != nil {
				return fmt.Errorf("scan organization membership: %w", err)
			}
			result = append(result, item)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate organization memberships: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
