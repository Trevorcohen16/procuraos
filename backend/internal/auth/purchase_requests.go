package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/procurement"
	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
)

func (s *Service) listPurchaseRequests(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	items, err := procurement.List(ctx, s.pool, userID, r.PathValue("orgID"))
	if err != nil {
		if errors.Is(err, tenantdb.ErrOrganizationAccessDenied) {
			http.Error(w, "Organization access denied", http.StatusForbidden)
		} else {
			http.Error(w, "Unable to list purchase requests", http.StatusServiceUnavailable)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"purchase_requests": items})
}

func (s *Service) createPurchaseRequest(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var body struct {
		Title        string                  `json:"title"`
		Description  string                  `json:"description"`
		CurrencyCode string                  `json:"currency_code"`
		NeededBy     string                  `json:"needed_by"`
		Items        []procurement.ItemInput `json:"items"`
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		http.Error(w, "Invalid purchase request body", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid purchase request body", http.StatusBadRequest)
		return
	}

	var neededBy *time.Time
	if body.NeededBy != "" {
		parsed, err := time.Parse("2006-01-02", body.NeededBy)
		if err != nil {
			http.Error(w, "Invalid needed-by date", http.StatusBadRequest)
			return
		}
		neededBy = &parsed
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	out, err := procurement.Create(ctx, s.pool, procurement.CreateInput{
		ActorUserID:    userID,
		OrganizationID: r.PathValue("orgID"),
		Title:          body.Title,
		Description:    body.Description,
		CurrencyCode:   body.CurrencyCode,
		NeededBy:       neededBy,
		Items:          body.Items,
	})
	if err != nil {
		switch {
		case errors.Is(err, procurement.ErrInvalidRequest):
			http.Error(w, "Purchase request details are invalid", http.StatusBadRequest)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "Organization access denied", http.StatusForbidden)
		default:
			http.Error(w, "Unable to create purchase request", http.StatusServiceUnavailable)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Service) submitPurchaseRequest(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	err := procurement.Submit(ctx, s.pool, userID, r.PathValue("orgID"), r.PathValue("requestID"))
	if err != nil {
		switch {
		case errors.Is(err, procurement.ErrInvalidRequest):
			http.Error(w, "A request must contain at least one item", http.StatusBadRequest)
		case errors.Is(err, procurement.ErrRequestNotFound):
			http.Error(w, "Purchase request not found", http.StatusNotFound)
		case errors.Is(err, procurement.ErrRequestState):
			http.Error(w, "Only draft requests can be submitted", http.StatusConflict)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "Organization access denied", http.StatusForbidden)
		default:
			http.Error(w, "Unable to submit purchase request", http.StatusServiceUnavailable)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) cancelPurchaseRequest(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	err := procurement.Cancel(ctx, s.pool, userID, r.PathValue("orgID"), r.PathValue("requestID"))
	if err != nil {
		switch {
		case errors.Is(err, procurement.ErrInvalidRequest):
			http.Error(w, "Invalid purchase request", http.StatusBadRequest)
		case errors.Is(err, procurement.ErrRequestNotFound):
			http.Error(w, "Purchase request not found", http.StatusNotFound)
		case errors.Is(err, procurement.ErrRequestState):
			http.Error(w, "Purchase request cannot be cancelled in its current state", http.StatusConflict)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "Organization access denied", http.StatusForbidden)
		default:
			http.Error(w, "Unable to cancel purchase request", http.StatusServiceUnavailable)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
