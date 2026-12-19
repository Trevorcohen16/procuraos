package supplier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"

	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidInput = errors.New("invalid supplier input")

type Supplier struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	RegistrationNumber string `json:"registration_number,omitempty"`
	TaxNumber          string `json:"tax_number,omitempty"`
	Email              string `json:"email,omitempty"`
	Phone              string `json:"phone,omitempty"`
	Website            string `json:"website,omitempty"`
	Status             string `json:"status"`
}

type CreateInput struct {
	ActorUserID    string
	OrganizationID string
	Name               string
	RegistrationNumber string
	TaxNumber          string
	Email              string
	Phone              string
	Website            string
}

func Create(ctx context.Context, pool *pgxpool.Pool, input CreateInput) (Supplier, error) {
	var result Supplier
	if pool == nil || strings.TrimSpace(input.ActorUserID) == "" || strings.TrimSpace(input.OrganizationID) == "" {
		return result, ErrInvalidInput
	}
	input.Name = strings.TrimSpace(input.Name)
	input.RegistrationNumber = strings.TrimSpace(input.RegistrationNumber)
	input.TaxNumber = strings.TrimSpace(input.TaxNumber)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)
	input.Website = strings.TrimSpace(input.Website)
	if err := validate(input); err != nil {
		return result, err
	}

	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, input.ActorUserID, input.OrganizationID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO suppliers (
				organization_id, name, registration_number, tax_number,
				email, phone, website, created_by
			) VALUES ($1::uuid, $2, nullif($3, ''), nullif($4, ''),
			          nullif($5, ''), nullif($6, ''), nullif($7, ''), $8::uuid)
			RETURNING id::text, name, coalesce(registration_number, ''),
			          coalesce(tax_number, ''), coalesce(email, ''),
			          coalesce(phone, ''), coalesce(website, ''), status
		`, input.OrganizationID, input.Name, input.RegistrationNumber, input.TaxNumber,
			input.Email, input.Phone, input.Website, input.ActorUserID).Scan(
			&result.ID, &result.Name, &result.RegistrationNumber, &result.TaxNumber,
			&result.Email, &result.Phone, &result.Website, &result.Status,
		)
		if err != nil {
			return fmt.Errorf("insert supplier: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"name": result.Name, "status": result.Status})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
			VALUES ($1::uuid, $2::uuid, 'supplier.created', 'supplier', $3::uuid, $4::jsonb)
		`, input.OrganizationID, input.ActorUserID, result.ID, string(metadata)); err != nil {
			return fmt.Errorf("audit supplier creation: %w", err)
		}
		return nil
	})
	if err != nil {
		return Supplier{}, err
	}
	return result, nil
}

func List(ctx context.Context, pool *pgxpool.Pool, actorID, organizationID string) ([]Supplier, error) {
	if pool == nil || strings.TrimSpace(actorID) == "" || strings.TrimSpace(organizationID) == "" {
		return nil, ErrInvalidInput
	}
	var items []Supplier
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, organizationID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, name, coalesce(registration_number, ''),
			       coalesce(tax_number, ''), coalesce(email, ''),
			       coalesce(phone, ''), coalesce(website, ''), status
			FROM suppliers
			WHERE organization_id = $1::uuid
			ORDER BY created_at DESC, id
			LIMIT 200
		`, organizationID)
		if err != nil {
			return fmt.Errorf("query suppliers: %w", err)
		}
		defer rows.Close()
		items = make([]Supplier, 0)
		for rows.Next() {
			var item Supplier
			if err := rows.Scan(&item.ID, &item.Name, &item.RegistrationNumber, &item.TaxNumber,
				&item.Email, &item.Phone, &item.Website, &item.Status); err != nil {
				return fmt.Errorf("scan supplier: %w", err)
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func validate(input CreateInput) error {
	if input.Name == "" || len(input.Name) > 200 ||
		len(input.RegistrationNumber) > 100 || len(input.TaxNumber) > 100 ||
		len(input.Email) > 254 || len(input.Phone) > 50 || len(input.Website) > 2048 {
		return ErrInvalidInput
	}
	if input.Email != "" {
		address, err := mail.ParseAddress(input.Email)
		if err != nil || address.Address != input.Email {
			return ErrInvalidInput
		}
	}
	if input.Website != "" {
		parsed, err := url.ParseRequestURI(input.Website)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			return ErrInvalidInput
		}
	}
	return nil
}
