package supplier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Contact struct {
	ID        string `json:"id"`
	SupplierID string `json:"supplier_id"`
	Name      string `json:"name"`
	Title     string `json:"title,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
	IsPrimary bool   `json:"is_primary"`
}

type CreateContactInput struct {
	ActorUserID    string
	OrganizationID string
	SupplierID     string
	Name           string
	Title          string
	Email          string
	Phone          string
	IsPrimary      bool
}

// CreateContact writes a supplier contact and its audit event in one tenant transaction.
func CreateContact(ctx context.Context, pool *pgxpool.Pool, input CreateContactInput) (Contact, error) {
	var result Contact
	input.Name = strings.TrimSpace(input.Name)
	input.Title = strings.TrimSpace(input.Title)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)
	if pool == nil || strings.TrimSpace(input.ActorUserID) == "" ||
		strings.TrimSpace(input.OrganizationID) == "" || strings.TrimSpace(input.SupplierID) == "" ||
		input.Name == "" || len(input.Name) > 200 || len(input.Title) > 120 ||
		len(input.Email) > 254 || len(input.Phone) > 50 {
		return result, ErrInvalidInput
	}
	if input.Email != "" {
		address, err := mail.ParseAddress(input.Email)
		if err != nil || address.Address != input.Email {
			return result, ErrInvalidInput
		}
	}

	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, input.ActorUserID, input.OrganizationID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO supplier_contacts
				(organization_id, supplier_id, name, title, email, phone, is_primary, created_by)
			VALUES ($1::uuid, $2::uuid, $3, nullif($4, ''), nullif($5, ''), nullif($6, ''), $7, $8::uuid)
			RETURNING id::text, supplier_id::text, name, coalesce(title, ''),
			          coalesce(email, ''), coalesce(phone, ''), is_primary
		`, input.OrganizationID, input.SupplierID, input.Name, input.Title,
			input.Email, input.Phone, input.IsPrimary, input.ActorUserID).Scan(
			&result.ID, &result.SupplierID, &result.Name, &result.Title,
			&result.Email, &result.Phone, &result.IsPrimary,
		)
		if err != nil {
			return fmt.Errorf("insert supplier contact: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"name": result.Name, "supplier_id": result.SupplierID})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
			VALUES ($1::uuid, $2::uuid, 'supplier.contact.created', 'supplier_contact', $3::uuid, $4::jsonb)
		`, input.OrganizationID, input.ActorUserID, result.ID, string(metadata)); err != nil {
			return fmt.Errorf("audit supplier contact creation: %w", err)
		}
		return nil
	})
	if err != nil {
		return Contact{}, err
	}
	return result, nil
}

// ListContacts returns contacts only for a supplier within the verified tenant.
func ListContacts(ctx context.Context, pool *pgxpool.Pool, actorID, organizationID, supplierID string) ([]Contact, error) {
	if pool == nil || strings.TrimSpace(actorID) == "" ||
		strings.TrimSpace(organizationID) == "" || strings.TrimSpace(supplierID) == "" {
		return nil, ErrInvalidInput
	}
	var items []Contact
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, organizationID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, supplier_id::text, name, coalesce(title, ''),
			       coalesce(email, ''), coalesce(phone, ''), is_primary
			FROM supplier_contacts
			WHERE organization_id = $1::uuid AND supplier_id = $2::uuid
			ORDER BY is_primary DESC, name, id
		`, organizationID, supplierID)
		if err != nil {
			return fmt.Errorf("query supplier contacts: %w", err)
		}
		defer rows.Close()
		items = make([]Contact, 0)
		for rows.Next() {
			var item Contact
			if err := rows.Scan(&item.ID, &item.SupplierID, &item.Name, &item.Title,
				&item.Email, &item.Phone, &item.IsPrimary); err != nil {
				return fmt.Errorf("scan supplier contact: %w", err)
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSupplierNotFound
		}
		return nil, err
	}
	return items, nil
}
