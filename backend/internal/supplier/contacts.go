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
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Contact struct {
	ID         string `json:"id"`
	SupplierID string `json:"supplier_id"`
	Name       string `json:"name"`
	Title      string `json:"title,omitempty"`
	Email      string `json:"email,omitempty"`
	Phone      string `json:"phone,omitempty"`
	IsPrimary  bool   `json:"is_primary"`
}

var (
	ErrContactNotFound       = fmt.Errorf("supplier contact not found")
	ErrPrimaryContactExists  = fmt.Errorf("supplier already has a primary contact")
)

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
		validateContact(input.Name, input.Title, input.Email, input.Phone) != nil {
		return result, ErrInvalidInput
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
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "supplier_contacts_one_primary_idx" {
				return ErrPrimaryContactExists
			}
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return ErrSupplierNotFound
			}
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
		var supplierExists bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM suppliers
				WHERE id = $1::uuid AND organization_id = $2::uuid
			)
		`, supplierID, organizationID).Scan(&supplierExists); err != nil {
			return fmt.Errorf("verify supplier for contacts: %w", err)
		}
		if !supplierExists {
			return ErrSupplierNotFound
		}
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
		return nil, err
	}
	return items, nil
}

func validateContact(name, title, email, phone string) error {
	if strings.TrimSpace(name) == "" || len(name) > 200 ||
		len(title) > 120 || len(email) > 254 || len(phone) > 50 {
		return ErrInvalidInput
	}
	if email != "" {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email {
			return ErrInvalidInput
		}
	}
	return nil
}

type UpdateContactInput struct {
	ActorUserID    string
	OrganizationID string
	SupplierID     string
	ContactID      string
	Name           string
	Title          string
	Email          string
	Phone          string
	IsPrimary      bool
}

// UpdateContact replaces editable contact fields and records the change atomically.
func UpdateContact(ctx context.Context, pool *pgxpool.Pool, input UpdateContactInput) (Contact, error) {
	var result Contact
	input.Name = strings.TrimSpace(input.Name)
	input.Title = strings.TrimSpace(input.Title)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)
	if pool == nil || strings.TrimSpace(input.ActorUserID) == "" || strings.TrimSpace(input.OrganizationID) == "" ||
		strings.TrimSpace(input.SupplierID) == "" || strings.TrimSpace(input.ContactID) == "" ||
		validateContact(input.Name, input.Title, input.Email, input.Phone) != nil {
		return result, ErrInvalidInput
	}
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, input.ActorUserID, input.OrganizationID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE supplier_contacts
			SET name=$4, title=nullif($5,''), email=nullif($6,''), phone=nullif($7,''), is_primary=$8, updated_at=now()
			WHERE id=$1::uuid AND organization_id=$2::uuid AND supplier_id=$3::uuid
			RETURNING id::text, supplier_id::text, name, coalesce(title,''), coalesce(email,''), coalesce(phone,''), is_primary
		`, input.ContactID, input.OrganizationID, input.SupplierID, input.Name, input.Title, input.Email, input.Phone, input.IsPrimary).
			Scan(&result.ID, &result.SupplierID, &result.Name, &result.Title, &result.Email, &result.Phone, &result.IsPrimary)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "supplier_contacts_one_primary_idx" {
				return ErrPrimaryContactExists
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrContactNotFound
			}
			return fmt.Errorf("update supplier contact: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"name": result.Name, "supplier_id": result.SupplierID})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
			VALUES ($1::uuid,$2::uuid,'supplier.contact.updated','supplier_contact',$3::uuid,$4::jsonb)
		`, input.OrganizationID, input.ActorUserID, result.ID, string(metadata)); err != nil {
			return fmt.Errorf("audit supplier contact update: %w", err)
		}
		return nil
	})
	if err != nil {
		return Contact{}, err
	}
	return result, nil
}

// DeleteContact removes a contact and writes its audit event in the same transaction.
func DeleteContact(ctx context.Context, pool *pgxpool.Pool, actorID, organizationID, supplierID, contactID string) error {
	if pool == nil || strings.TrimSpace(actorID) == "" || strings.TrimSpace(organizationID) == "" ||
		strings.TrimSpace(supplierID) == "" || strings.TrimSpace(contactID) == "" {
		return ErrInvalidInput
	}
	return tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, organizationID, func(tx pgx.Tx) error {
		var name string
		err := tx.QueryRow(ctx, `
			DELETE FROM supplier_contacts
			WHERE id=$1::uuid AND organization_id=$2::uuid AND supplier_id=$3::uuid
			RETURNING name
		`, contactID, organizationID, supplierID).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrContactNotFound
		}
		if err != nil {
			return fmt.Errorf("delete supplier contact: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"name": name, "supplier_id": supplierID})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
			VALUES ($1::uuid,$2::uuid,'supplier.contact.deleted','supplier_contact',$3::uuid,$4::jsonb)
		`, organizationID, actorID, contactID, string(metadata)); err != nil {
			return fmt.Errorf("audit supplier contact deletion: %w", err)
		}
		return nil
	})
}
