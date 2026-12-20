package supplier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"

	"github.com/Trevorcohen16/procuraos/backend/internal/authorization"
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
	ActorUserID        string
	OrganizationID     string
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

type UpdateInput struct {
	ActorUserID        string
	OrganizationID     string
	SupplierID         string
	Name               string
	RegistrationNumber string
	TaxNumber          string
	Email              string
	Phone              string
	Website            string
	Status             string
}

// Update changes supplier details and lifecycle status atomically with its audit event.
func Update(ctx context.Context, pool *pgxpool.Pool, input UpdateInput) (Supplier, error) {
	var result Supplier
	if pool == nil || strings.TrimSpace(input.ActorUserID) == "" ||
		strings.TrimSpace(input.OrganizationID) == "" || strings.TrimSpace(input.SupplierID) == "" {
		return result, ErrInvalidInput
	}
	createInput := CreateInput{
		Name: input.Name, RegistrationNumber: input.RegistrationNumber,
		TaxNumber: input.TaxNumber, Email: input.Email, Phone: input.Phone, Website: input.Website,
	}
	createInput.Name = strings.TrimSpace(createInput.Name)
	createInput.RegistrationNumber = strings.TrimSpace(createInput.RegistrationNumber)
	createInput.TaxNumber = strings.TrimSpace(createInput.TaxNumber)
	createInput.Email = strings.ToLower(strings.TrimSpace(createInput.Email))
	createInput.Phone = strings.TrimSpace(createInput.Phone)
	createInput.Website = strings.TrimSpace(createInput.Website)
	input.Status = strings.TrimSpace(input.Status)
	if validate(createInput) != nil || !validStatus(input.Status) {
		return result, ErrInvalidInput
	}

	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, input.ActorUserID, input.OrganizationID, func(tx pgx.Tx) error {
		var currentStatus, actorRole string
		err := tx.QueryRow(ctx, `
			SELECT s.status, m.role
			FROM suppliers s
			JOIN organization_memberships m
			  ON m.organization_id = s.organization_id
			 AND m.user_id = $3::uuid
			 AND m.status = 'active'
			WHERE s.organization_id = $1::uuid AND s.id = $2::uuid
			FOR UPDATE OF s
		`, input.OrganizationID, input.SupplierID, input.ActorUserID).Scan(&currentStatus, &actorRole)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSupplierNotFound
		}
		if err != nil {
			return fmt.Errorf("load supplier status and actor role: %w", err)
		}
		if currentStatus != input.Status && !authorization.HasPermission(actorRole, authorization.SuppliersVerify) {
			return ErrSupplierStatusForbidden
		}

		err = tx.QueryRow(ctx, `
			UPDATE suppliers
			SET name = $3, registration_number = nullif($4, ''),
			    tax_number = nullif($5, ''), email = nullif($6, ''),
			    phone = nullif($7, ''), website = nullif($8, ''),
			    status = $9, updated_at = now()
			WHERE organization_id = $1::uuid AND id = $2::uuid
			RETURNING id::text, name, coalesce(registration_number, ''),
			          coalesce(tax_number, ''), coalesce(email, ''),
			          coalesce(phone, ''), coalesce(website, ''), status
		`, input.OrganizationID, input.SupplierID, createInput.Name,
			createInput.RegistrationNumber, createInput.TaxNumber, createInput.Email,
			createInput.Phone, createInput.Website, input.Status).Scan(
			&result.ID, &result.Name, &result.RegistrationNumber, &result.TaxNumber,
			&result.Email, &result.Phone, &result.Website, &result.Status,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrSupplierNotFound
			}
			return fmt.Errorf("update supplier: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"name": result.Name, "status": result.Status})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
			VALUES ($1::uuid, $2::uuid, 'supplier.updated', 'supplier', $3::uuid, $4::jsonb)
		`, input.OrganizationID, input.ActorUserID, result.ID, string(metadata)); err != nil {
			return fmt.Errorf("audit supplier update: %w", err)
		}
		return nil
	})
	if err != nil {
		return Supplier{}, err
	}
	return result, nil
}

var ErrSupplierNotFound = errors.New("supplier not found")
var ErrSupplierStatusForbidden = errors.New("supplier status change requires verification permission")

func validStatus(status string) bool {
	switch status {
	case "pending", "active", "suspended", "rejected":
		return true
	default:
		return false
	}
}
