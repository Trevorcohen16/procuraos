package supplier

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/authorization"
	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDocumentNotFound  = errors.New("supplier document not found")
	ErrDocumentForbidden = errors.New("supplier document verification permission required")
)

type Document struct {
	ID               string    `json:"id"`
	SupplierID       string    `json:"supplier_id"`
	DocumentType     string    `json:"document_type"`
	FileName         string    `json:"file_name"`
	ContentType      string    `json:"content_type"`
	ByteSize         int64     `json:"byte_size"`
	SHA256           string    `json:"sha256"`
	Status           string    `json:"status"`
	VerificationNote string    `json:"verification_note,omitempty"`
	ExpiresAt        *string   `json:"expires_at,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type RegisterDocumentInput struct {
	ActorUserID    string
	OrganizationID string
	SupplierID     string
	DocumentType   string
	FileName       string
	ContentType    string
	ByteSize       int64
	SHA256         []byte
	ObjectKey      string
	ExpiresAt      *time.Time
}

// RegisterDocument records metadata only. The caller must first store the bytes
// in private object storage and supply its opaque key; public URLs are rejected.
func RegisterDocument(ctx context.Context, pool *pgxpool.Pool, input RegisterDocumentInput) (Document, error) {
	var result Document
	input.DocumentType = strings.TrimSpace(input.DocumentType)
	input.FileName = strings.TrimSpace(input.FileName)
	input.ContentType = strings.TrimSpace(input.ContentType)
	input.ObjectKey = strings.TrimSpace(input.ObjectKey)
	if pool == nil || input.ActorUserID == "" || input.OrganizationID == "" || input.SupplierID == "" ||
		input.FileName == "" || len(input.FileName) > 255 || strings.ContainsAny(input.FileName, "/\\") ||
		input.ByteSize < 1 || input.ByteSize > 25*1024*1024 || len(input.SHA256) != 32 ||
		!validDocumentObjectKey(input.ObjectKey, input.OrganizationID, input.SupplierID) ||
		!validDocumentType(input.DocumentType) || !validDocumentContentType(input.ContentType) {
		return result, ErrInvalidInput
	}
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, input.ActorUserID, input.OrganizationID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO supplier_documents
				(organization_id, supplier_id, document_type, file_name, content_type,
				 byte_size, sha256, object_key, expires_at, uploaded_by)
			VALUES ($1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8,$9,$10::uuid)
			RETURNING id::text, supplier_id::text, document_type, file_name, content_type,
			          byte_size, encode(sha256,'hex'), status, coalesce(verification_note,''),
			          expires_at::text, created_at
		`, input.OrganizationID, input.SupplierID, input.DocumentType, input.FileName,
			input.ContentType, input.ByteSize, input.SHA256, input.ObjectKey, input.ExpiresAt,
			input.ActorUserID).Scan(&result.ID, &result.SupplierID, &result.DocumentType,
			&result.FileName, &result.ContentType, &result.ByteSize, &result.SHA256,
			&result.Status, &result.VerificationNote, &result.ExpiresAt, &result.CreatedAt)
		if err != nil {
			return fmt.Errorf("register supplier document: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"supplier_id": result.SupplierID, "document_type": result.DocumentType, "file_name": result.FileName, "sha256": hex.EncodeToString(input.SHA256)})
		_, err = tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id, actor_user_id, action, entity_type, entity_id, metadata)
			VALUES ($1::uuid,$2::uuid,'supplier.document.registered','supplier_document',$3::uuid,$4::jsonb)
		`, input.OrganizationID, input.ActorUserID, result.ID, string(metadata))
		if err != nil {
			return fmt.Errorf("audit supplier document registration: %w", err)
		}
		return nil
	})
	if err != nil {
		return Document{}, err
	}
	return result, nil
}

func ListDocuments(ctx context.Context, pool *pgxpool.Pool, actorID, organizationID, supplierID string) ([]Document, error) {
	if pool == nil || actorID == "" || organizationID == "" || supplierID == "" {
		return nil, ErrInvalidInput
	}
	var items []Document
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, organizationID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, supplier_id::text, document_type, file_name, content_type,
			       byte_size, encode(sha256,'hex'), status, coalesce(verification_note,''),
			       expires_at::text, created_at
			FROM supplier_documents
			WHERE organization_id=$1::uuid AND supplier_id=$2::uuid
			ORDER BY created_at DESC, id
		`, organizationID, supplierID)
		if err != nil {
			return fmt.Errorf("list supplier documents: %w", err)
		}
		defer rows.Close()
		items = make([]Document, 0)
		for rows.Next() {
			var item Document
			if err := rows.Scan(&item.ID, &item.SupplierID, &item.DocumentType, &item.FileName, &item.ContentType,
				&item.ByteSize, &item.SHA256, &item.Status, &item.VerificationNote, &item.ExpiresAt, &item.CreatedAt); err != nil {
				return fmt.Errorf("scan supplier document: %w", err)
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

type VerifyDocumentInput struct {
	ActorUserID    string
	OrganizationID string
	SupplierID     string
	DocumentID     string
	Status         string
	Note           string
}

// VerifyDocument enforces separation of duties using the current database role.
func VerifyDocument(ctx context.Context, pool *pgxpool.Pool, input VerifyDocumentInput) error {
	input.Status = strings.TrimSpace(input.Status)
	input.Note = strings.TrimSpace(input.Note)
	if pool == nil || input.ActorUserID == "" || input.OrganizationID == "" || input.SupplierID == "" ||
		input.DocumentID == "" || (input.Status != "verified" && input.Status != "rejected") || len(input.Note) > 2000 {
		return ErrInvalidInput
	}
	return tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, input.ActorUserID, input.OrganizationID, func(tx pgx.Tx) error {
		var role string
		if err := tx.QueryRow(ctx, `SELECT role FROM organization_memberships WHERE organization_id=$1::uuid AND user_id=$2::uuid AND status='active'`,
			input.OrganizationID, input.ActorUserID).Scan(&role); err != nil {
			return fmt.Errorf("load verifier role: %w", err)
		}
		if !authorization.HasPermission(role, authorization.SuppliersVerify) {
			return ErrDocumentForbidden
		}
		var supplierID string
		err := tx.QueryRow(ctx, `
			UPDATE supplier_documents
			SET status=$4, verification_note=nullif($5,''), verified_by=$6::uuid, verified_at=now(), updated_at=now()
			WHERE id=$1::uuid AND organization_id=$2::uuid AND supplier_id=$3::uuid
			RETURNING supplier_id::text
		`, input.DocumentID, input.OrganizationID, input.SupplierID, input.Status, input.Note, input.ActorUserID).Scan(&supplierID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDocumentNotFound
		}
		if err != nil {
			return fmt.Errorf("verify supplier document: %w", err)
		}
		metadata, _ := json.Marshal(map[string]string{"supplier_id": supplierID, "status": input.Status, "note": input.Note})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_events (organization_id,actor_user_id,action,entity_type,entity_id,metadata)
			VALUES ($1::uuid,$2::uuid,'supplier.document.'||$3,'supplier_document',$4::uuid,$5::jsonb)
		`, input.OrganizationID, input.ActorUserID, input.Status, input.DocumentID, string(metadata)); err != nil {
			return fmt.Errorf("audit supplier document verification: %w", err)
		}
		return nil
	})
}

// validDocumentObjectKey accepts only the exact tenant/supplier namespace and
// one opaque filename token. It rejects nested paths, traversal, URLs and
// control characters before a storage adapter ever sees the key.
func validDocumentObjectKey(key, organizationID, supplierID string) bool {
	prefix := organizationID + "/" + supplierID + "/"
	if !strings.HasPrefix(key, prefix) || len(key) > 512 {
		return false
	}
	objectID := strings.TrimPrefix(key, prefix)
	if objectID == "" || len(objectID) > 128 || objectID == "." || objectID == ".." {
		return false
	}
	for _, r := range objectID {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func validDocumentType(value string) bool {
	switch value {
	case "registration", "tax", "insurance", "banking", "certification", "other":
		return true
	}
	return false
}
func validDocumentContentType(value string) bool {
	switch value {
	case "application/pdf", "image/jpeg", "image/png":
		return true
	}
	return false
}
