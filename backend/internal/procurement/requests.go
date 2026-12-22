// Package procurement implements tenant-scoped purchasing workflows.
package procurement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidRequest = errors.New("invalid purchase request")
var ErrRequestNotFound = errors.New("purchase request not found")
var ErrRequestState = errors.New("purchase request cannot be changed in its current state")

type ItemInput struct {
	Description    string `json:"description"`
	Quantity       string `json:"quantity"`
	UnitPriceMinor int64  `json:"unit_price_minor"`
}
type CreateInput struct {
	ActorUserID    string
	OrganizationID string
	Title          string
	Description    string
	CurrencyCode   string
	NeededBy       *time.Time
	Items          []ItemInput
}
type Item struct {
	ID             string `json:"id"`
	Description    string `json:"description"`
	Quantity       string `json:"quantity"`
	UnitPriceMinor int64  `json:"unit_price_minor"`
}
type Request struct {
	ID            string     `json:"id"`
	RequestNumber int64      `json:"request_number"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	CurrencyCode  string     `json:"currency_code"`
	NeededBy      *time.Time `json:"needed_by,omitempty"`
	Status        string     `json:"status"`
	RequestedBy   string     `json:"requested_by"`
	CreatedAt     time.Time  `json:"created_at"`
	Items         []Item     `json:"items"`
}

func Create(ctx context.Context, pool *pgxpool.Pool, in CreateInput) (Request, error) {
	var out Request
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.CurrencyCode = strings.ToUpper(strings.TrimSpace(in.CurrencyCode))
	if pool == nil || in.ActorUserID == "" || in.OrganizationID == "" || len(in.Title) < 3 || len(in.Title) > 200 || len(in.Description) > 5000 || len(in.CurrencyCode) != 3 || len(in.Items) == 0 || len(in.Items) > 100 {
		return out, ErrInvalidRequest
	}
	for _, it := range in.Items {
		if strings.TrimSpace(it.Description) == "" || len(it.Description) > 500 || it.UnitPriceMinor < 0 || !validQuantity(it.Quantity) {
			return out, ErrInvalidRequest
		}
	}
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, in.ActorUserID, in.OrganizationID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO purchase_requests(organization_id,title,description,currency_code,needed_by,requested_by) VALUES($1::uuid,$2,$3,$4,$5,$6::uuid) RETURNING id::text,request_number,title,description,currency_code,needed_by,status,requested_by::text,created_at`, in.OrganizationID, in.Title, in.Description, in.CurrencyCode, in.NeededBy, in.ActorUserID).Scan(&out.ID, &out.RequestNumber, &out.Title, &out.Description, &out.CurrencyCode, &out.NeededBy, &out.Status, &out.RequestedBy, &out.CreatedAt)
		if err != nil {
			return fmt.Errorf("create purchase request: %w", err)
		}
		out.Items = make([]Item, 0, len(in.Items))
		for _, it := range in.Items {
			var item Item
			err = tx.QueryRow(ctx, `INSERT INTO purchase_request_items(organization_id,request_id,description,quantity,unit_price_minor) VALUES($1::uuid,$2::uuid,$3,$4::numeric,$5) RETURNING id::text,description,quantity::text,unit_price_minor`, in.OrganizationID, out.ID, strings.TrimSpace(it.Description), it.Quantity, it.UnitPriceMinor).Scan(&item.ID, &item.Description, &item.Quantity, &item.UnitPriceMinor)
			if err != nil {
				return fmt.Errorf("create request item: %w", err)
			}
			out.Items = append(out.Items, item)
		}
		metadata, _ := json.Marshal(map[string]any{"title": out.Title, "items": len(out.Items)})
		_, err = tx.Exec(ctx, `INSERT INTO audit_events(organization_id,actor_user_id,action,entity_type,entity_id,metadata) VALUES($1::uuid,$2::uuid,'purchase_request.created','purchase_request',$3::uuid,$4::jsonb)`, in.OrganizationID, in.ActorUserID, out.ID, string(metadata))
		return err
	})
	return out, err
}

func List(ctx context.Context, pool *pgxpool.Pool, actorID, orgID string) ([]Request, error) {
	var out []Request
	err := tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, orgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id::text,request_number,title,description,currency_code,needed_by,status,requested_by::text,created_at FROM purchase_requests WHERE organization_id=$1::uuid ORDER BY created_at DESC LIMIT 200`, orgID)
		if err != nil {
			return err
		}
		out = make([]Request, 0)
		for rows.Next() {
			var r Request
			if err := rows.Scan(&r.ID, &r.RequestNumber, &r.Title, &r.Description, &r.CurrencyCode, &r.NeededBy, &r.Status, &r.RequestedBy, &r.CreatedAt); err != nil {
				rows.Close()
				return err
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		for i := range out {
			out[i].Items = make([]Item, 0)
			ir, err := tx.Query(ctx, `SELECT id::text,description,quantity::text,unit_price_minor FROM purchase_request_items WHERE organization_id=$1::uuid AND request_id=$2::uuid ORDER BY created_at,id`, orgID, out[i].ID)
			if err != nil {
				return err
			}
			for ir.Next() {
				var item Item
				if err := ir.Scan(&item.ID, &item.Description, &item.Quantity, &item.UnitPriceMinor); err != nil {
					ir.Close()
					return err
				}
				out[i].Items = append(out[i].Items, item)
			}
			if err := ir.Err(); err != nil {
				ir.Close()
				return err
			}
			ir.Close()
		}
		return nil
	})
	return out, err
}

func Submit(ctx context.Context, pool *pgxpool.Pool, actorID, orgID, requestID string) error {
	return tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, orgID, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM purchase_requests WHERE organization_id=$1::uuid AND id=$2::uuid AND requested_by=$3::uuid FOR UPDATE`, orgID, requestID, actorID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRequestNotFound
		}
		if err != nil {
			return err
		}
		if status != "draft" {
			return ErrRequestState
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM purchase_request_items WHERE organization_id=$1::uuid AND request_id=$2::uuid`, orgID, requestID).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return ErrInvalidRequest
		}
		if _, err := tx.Exec(ctx, `UPDATE purchase_requests SET status='submitted',submitted_at=now(),updated_at=now() WHERE organization_id=$1::uuid AND id=$2::uuid`, orgID, requestID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO audit_events(organization_id,actor_user_id,action,entity_type,entity_id) VALUES($1::uuid,$2::uuid,'purchase_request.submitted','purchase_request',$3::uuid)`, orgID, actorID, requestID)
		return err
	})
}

func validQuantity(v string) bool {
	if len(v) == 0 || len(v) > 18 {
		return false
	}
	for _, ch := range v {
		if (ch < '0' || ch > '9') && ch != '.' {
			return false
		}
	}
	parts := strings.Split(v, ".")
	if len(parts) > 2 || (len(parts) == 2 && (len(parts[1]) == 0 || len(parts[1]) > 3)) {
		return false
	}
	r, ok := new(big.Rat).SetString(v)
	return ok && r.Sign() > 0 && r.Cmp(new(big.Rat).SetInt64(100000000000)) < 0
}


 // Cancel allows only the original requester to cancel their own draft or
 // submitted request. The row lock makes cancellation race-safe against submit.
func Cancel(ctx context.Context, pool *pgxpool.Pool, actorID, orgID, requestID string) error {
	if pool == nil || actorID == "" || orgID == "" || requestID == "" {
		return ErrInvalidRequest
	}
	return tenantdb.WithVerifiedOrganizationTransaction(ctx, pool, actorID, orgID, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `
			SELECT status
			FROM purchase_requests
			WHERE organization_id = $1::uuid AND id = $2::uuid AND requested_by = $3::uuid
			FOR UPDATE
		`, orgID, requestID, actorID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRequestNotFound
		}
		if err != nil {
			return err
		}
		if status != "draft" && status != "submitted" {
			return ErrRequestState
		}
		if _, err := tx.Exec(ctx, `
			UPDATE purchase_requests
			SET status = 'cancelled', submitted_at = NULL, updated_at = now()
			WHERE organization_id = $1::uuid AND id = $2::uuid
		`, orgID, requestID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO audit_events(organization_id, actor_user_id, action, entity_type, entity_id)
			VALUES ($1::uuid, $2::uuid, 'purchase_request.cancelled', 'purchase_request', $3::uuid)
		`, orgID, actorID, requestID)
		return err
	})
}
