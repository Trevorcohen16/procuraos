// Package organization contains organization onboarding use cases.
package organization

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrMissingUserID    = errors.New("organization creation requires an authenticated user")
	ErrMissingName      = errors.New("organization name is required")
	ErrInvalidSlug      = errors.New("organization name must contain letters or numbers")
	ErrInvalidCurrency  = errors.New("default currency must be a three-letter ISO currency code")
	ErrInvalidCountry   = errors.New("country code must be a two-letter ISO country code")
)

type CreateInput struct {
	// UserID must be supplied by verified authentication middleware, never by
	// a client-controlled request field.
	UserID          string
	Name            string
	LegalName       string
	CountryCode     string
	DefaultCurrency string
}

type Organization struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	LegalName       *string `json:"legal_name,omitempty"`
	CountryCode     *string `json:"country_code,omitempty"`
	DefaultCurrency string  `json:"default_currency"`
	Role            string  `json:"role"`
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = nonSlugChars.ReplaceAllString(value, "-")
	return strings.Trim(value, "-")
}

// Create provisions an organization and its initial owner membership in one
// transaction. It intentionally accepts a trusted user ID from the caller;
// authentication and active-account verification belong in the HTTP layer.
func Create(ctx context.Context, pool *pgxpool.Pool, input CreateInput) (Organization, error) {
	var result Organization
	if pool == nil {
		return result, errors.New("organization database pool is nil")
	}
	userID := strings.TrimSpace(input.UserID)
	if userID == "" {
		return result, ErrMissingUserID
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return result, ErrMissingName
	}
	slug := slugify(name)
	if slug == "" {
		return result, ErrInvalidSlug
	}

	currency := strings.ToUpper(strings.TrimSpace(input.DefaultCurrency))
	if currency == "" {
		currency = "USD"
	}
	if len(currency) != 3 || !isUpperASCII(currency) {
		return result, ErrInvalidCurrency
	}
	country := strings.ToUpper(strings.TrimSpace(input.CountryCode))
	if country != "" && (len(country) != 2 || !isUpperASCII(country)) {
		return result, ErrInvalidCountry
	}

	var legalName *string
	if value := strings.TrimSpace(input.LegalName); value != "" {
		legalName = &value
	}
	var countryCode *string
	if country != "" {
		countryCode = &country
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return result, fmt.Errorf("begin organization creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Bootstrap phase: establish only the verified user identity. The
	// organizations INSERT policy permits a user to create their own org.
	if _, err = tx.Exec(ctx, `
		SELECT set_config('app.user_id', $1, true),
		       set_config('app.org_id', '', true)
	`, userID); err != nil {
		return result, fmt.Errorf("set organization bootstrap context: %w", err)
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO organizations
			(name, slug, legal_name, country_code, default_currency, created_by)
		VALUES ($1, $2, $3, $4, $5, $6::uuid)
		RETURNING id::text, name, slug, legal_name, country_code, default_currency
	`, name, slug, legalName, countryCode, currency, userID).Scan(
		&result.ID, &result.Name, &result.Slug, &result.LegalName,
		&result.CountryCode, &result.DefaultCurrency,
	)
	if err != nil {
		return Organization{}, fmt.Errorf("create organization: %w", err)
	}

	// Tenant phase: membership writes require the newly created organization
	// context. Both steps remain atomic with the organization INSERT.
	if _, err = tx.Exec(ctx, `
		SELECT set_config('app.org_id', $1, true)
	`, result.ID); err != nil {
		return Organization{}, fmt.Errorf("set new organization context: %w", err)
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO organization_memberships (organization_id, user_id, role, status)
		VALUES ($1::uuid, $2::uuid, 'owner', 'active')
	`, result.ID, userID); err != nil {
		return Organization{}, fmt.Errorf("create initial owner membership: %w", err)
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id)
		VALUES ($1::uuid, $2::uuid, 'organization.created', 'organization', $1::uuid)
	`, result.ID, userID); err != nil {
		return Organization{}, fmt.Errorf("record organization creation: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return Organization{}, fmt.Errorf("commit organization creation: %w", err)
	}
	result.Role = "owner"
	return result, nil
}

func isUpperASCII(value string) bool {
	for _, char := range value {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return true
}
