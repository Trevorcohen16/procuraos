package organization

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InvitationSummary struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Role      string  `json:"role"`
	ExpiresAt string  `json:"expires_at"`
	CreatedAt string  `json:"created_at"`
	Status    string  `json:"status"`
}

func invitationAdminContext(ctx context.Context, tx pgx.Tx, actorID, orgID string) error {
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', $2, true)
	`, actorID, orgID); err != nil {
		return fmt.Errorf("set invitation administration context: %w", err)
	}
	var role string
	err := tx.QueryRow(ctx, `
		SELECT role FROM organization_memberships
		WHERE organization_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
	`, orgID, actorID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && role != "owner" && role != "admin") {
		return ErrInvitationForbidden
	}
	if err != nil {
		return fmt.Errorf("verify invitation administration permission: %w", err)
	}
	return nil
}

// ListInvitations returns metadata only. Token hashes and raw tokens are never exposed.
func ListInvitations(ctx context.Context, pool *pgxpool.Pool, actorID, orgID string) ([]InvitationSummary, error) {
	if pool == nil {
		return nil, errors.New("organization database pool is nil")
	}
	actorID, orgID = strings.TrimSpace(actorID), strings.TrimSpace(orgID)
	if actorID == "" {
		return nil, ErrMissingUserID
	}
	if orgID == "" {
		return nil, errors.New("organization ID is required")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin invitation listing: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := invitationAdminContext(ctx, tx, actorID, orgID); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `
		SELECT id::text, email, role, expires_at::text, created_at::text,
		       CASE
		         WHEN revoked_at IS NOT NULL THEN 'revoked'
		         WHEN accepted_at IS NOT NULL THEN 'accepted'
		         WHEN expires_at <= now() THEN 'expired'
		         ELSE 'pending'
		       END AS status
		FROM organization_invitations
		WHERE organization_id = $1::uuid
		ORDER BY created_at DESC
		LIMIT 100
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("query organization invitations: %w", err)
	}
	defer rows.Close()
	result := make([]InvitationSummary, 0)
	for rows.Next() {
		var item InvitationSummary
		if err := rows.Scan(&item.ID, &item.Email, &item.Role, &item.ExpiresAt, &item.CreatedAt, &item.Status); err != nil {
			return nil, fmt.Errorf("scan organization invitation: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization invitations: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit invitation listing: %w", err)
	}
	return result, nil
}

// RevokeInvitation only revokes a pending invitation in the selected organization.
func RevokeInvitation(ctx context.Context, pool *pgxpool.Pool, actorID, orgID, invitationID string) error {
	if pool == nil {
		return errors.New("organization database pool is nil")
	}
	actorID, orgID, invitationID = strings.TrimSpace(actorID), strings.TrimSpace(orgID), strings.TrimSpace(invitationID)
	if actorID == "" {
		return ErrMissingUserID
	}
	if orgID == "" || invitationID == "" {
		return errors.New("organization and invitation IDs are required")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin invitation revocation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := invitationAdminContext(ctx, tx, actorID, orgID); err != nil {
		return err
	}
	var email, role string
	err = tx.QueryRow(ctx, `
		SELECT email, role FROM organization_invitations
		WHERE id = $1::uuid AND organization_id = $2::uuid
		  AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
		FOR UPDATE
	`, invitationID, orgID).Scan(&email, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidInvitation
	}
	if err != nil {
		return fmt.Errorf("load invitation for revocation: %w", err)
	}
	tag, err := tx.Exec(ctx, `
		UPDATE organization_invitations SET revoked_at = now()
		WHERE id = $1::uuid AND organization_id = $2::uuid
		  AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
	`, invitationID, orgID)
	if err != nil {
		return fmt.Errorf("revoke organization invitation: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrInvalidInvitation
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
		VALUES ($1::uuid, $2::uuid, 'organization.invitation_revoked', 'organization_invitation', $3::uuid,
		        jsonb_build_object('email', $4::text, 'role', $5::text))
	`, orgID, actorID, invitationID, email, role); err != nil {
		return fmt.Errorf("audit invitation revocation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit invitation revocation: %w", err)
	}
	return nil
}
