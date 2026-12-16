package organization

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidInvitation       = errors.New("invitation is invalid, expired, or already used")
	ErrInvitationEmailMismatch = errors.New("invitation email does not match the signed-in account")
	ErrInvitationForbidden     = errors.New("only an organization owner or administrator can invite members")
	ErrInvalidInviteRole       = errors.New("the requested invitation role is not allowed")
)

type CreateInvitationInput struct {
	ActorUserID    string
	OrganizationID string
	Email          string
	Role           string
	TTL            time.Duration
}

type Invitation struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	ExpiresAt      time.Time `json:"expires_at"`
	// Token is returned once to a trusted delivery adapter. Never log or persist it.
	Token string `json:"-"`
}

var inviteRoles = map[string]struct{}{
	"admin": {}, "procurement_manager": {}, "procurement_officer": {},
	"finance_officer": {}, "manager": {}, "requester": {}, "auditor": {},
}

// CreateInvitation creates an invitation only for an active owner/admin.
// The raw random token is returned to the caller once; PostgreSQL stores SHA-256 only.
func CreateInvitation(ctx context.Context, pool *pgxpool.Pool, input CreateInvitationInput) (Invitation, error) {
	var result Invitation
	if pool == nil {
		return result, errors.New("organization database pool is nil")
	}
	actorID := strings.TrimSpace(input.ActorUserID)
	orgID := strings.TrimSpace(input.OrganizationID)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	role := strings.TrimSpace(input.Role)
	if actorID == "" {
		return result, ErrMissingUserID
	}
	parsedEmail, parseErr := mail.ParseAddress(email)
	if orgID == "" || parseErr != nil || parsedEmail.Address != email {
		return result, errors.New("organization and valid invite email are required")
	}
	if _, ok := inviteRoles[role]; !ok {
		return result, ErrInvalidInviteRole
	}
	ttl := input.TTL
	if ttl <= 0 || ttl > 30*24*time.Hour {
		ttl = 7 * 24 * time.Hour
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return result, fmt.Errorf("generate invitation token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))

	tx, err := pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin invitation creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', $2, true)
	`, actorID, orgID); err != nil {
		return result, fmt.Errorf("set invitation tenant context: %w", err)
	}

	var actorRole string
	err = tx.QueryRow(ctx, `
		SELECT role FROM organization_memberships
		WHERE organization_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
	`, orgID, actorID).Scan(&actorRole)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ErrInvitationForbidden
		}
		return result, fmt.Errorf("verify invitation permission: %w", err)
	}
	if actorRole != "owner" && actorRole != "admin" {
		return result, ErrInvitationForbidden
	}

	expires := time.Now().UTC().Add(ttl)
	err = tx.QueryRow(ctx, `
		INSERT INTO organization_invitations
			(organization_id, email, role, token_hash, invited_by, expires_at)
		VALUES ($1::uuid, $2, $3, decode($4, 'hex'), $5::uuid, $6)
		RETURNING id::text
	`, orgID, email, role, hex.EncodeToString(hash[:]), actorID, expires).Scan(&result.ID)
	if err != nil {
		return result, fmt.Errorf("insert organization invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
		VALUES ($1::uuid, $2::uuid, 'organization.invitation_created', 'organization_invitation', $3::uuid,
		        jsonb_build_object('email', $4::text, 'role', $5::text))
	`, orgID, actorID, result.ID, email, role); err != nil {
		return result, fmt.Errorf("audit invitation creation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("commit invitation creation: %w", err)
	}
	result.OrganizationID, result.Email, result.Role, result.ExpiresAt, result.Token =
		orgID, email, role, expires, token
	return result, nil
}

// AcceptInvitation requires a signed-in user whose email is already verified
// in the identity record. Token claim, membership creation and audit are atomic.
func AcceptInvitation(ctx context.Context, pool *pgxpool.Pool, userID, token string) (Organization, error) {
	var result Organization
	if pool == nil {
		return result, errors.New("organization database pool is nil")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return result, ErrMissingUserID
	}
	if token == "" || len(token) > 256 {
		return result, ErrInvalidInvitation
	}
	hash := sha256.Sum256([]byte(token))

	tx, err := pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin invitation acceptance: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.invitation_token_hash', $2, true)
	`, userID, hex.EncodeToString(hash[:])); err != nil {
		return result, fmt.Errorf("set invitation acceptance context: %w", err)
	}

	var invitedEmail, role string
	var invitationID string
	err = tx.QueryRow(ctx, `
		SELECT id::text, email, role FROM organization_invitations
		WHERE token_hash = decode($1, 'hex')
		  AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
		FOR UPDATE
	`, hex.EncodeToString(hash[:])).Scan(&invitationID, &invitedEmail, &role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ErrInvalidInvitation
		}
		return result, fmt.Errorf("resolve invitation token: %w", err)
	}

	var accountEmail string
	var verifiedAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT email, email_verified_at FROM users WHERE id = $1::uuid
	`, userID).Scan(&accountEmail, &verifiedAt); err != nil {
		return result, fmt.Errorf("load accepting account: %w", err)
	}
	if verifiedAt == nil || !strings.EqualFold(strings.TrimSpace(accountEmail), invitedEmail) {
		return result, ErrInvitationEmailMismatch
	}

	// The invitation is claimed before membership insertion. Both operations
	// share one transaction, so any failure rolls the claim back.
	err = tx.QueryRow(ctx, `
		UPDATE organization_invitations
		SET accepted_at = now(), accepted_by = $1::uuid
		WHERE token_hash = decode($2, 'hex')
		  AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
		RETURNING organization_id::text
	`, userID, hex.EncodeToString(hash[:])).Scan(&result.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Organization{}, ErrInvalidInvitation
		}
		return Organization{}, fmt.Errorf("claim invitation: %w", err)
	}
	orgID := result.ID
	if _, err := tx.Exec(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID); err != nil {
		return Organization{}, fmt.Errorf("set accepted organization context: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO organization_memberships (organization_id, user_id, role, status)
		VALUES ($1::uuid, $2::uuid, $3, 'active')
	`, orgID, userID, role); err != nil {
		return Organization{}, fmt.Errorf("create organization membership: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id)
		VALUES ($1::uuid, $2::uuid, 'organization.invitation_accepted', 'organization_invitation', $3::uuid)
	`, orgID, userID, invitationID); err != nil {
		return Organization{}, fmt.Errorf("audit invitation acceptance: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Organization{}, fmt.Errorf("commit invitation acceptance: %w", err)
	}
	result.Role = role
	return result, nil
}
