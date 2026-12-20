package auth

import (
    "context"
    "encoding/json"
    "errors"
    "net/http"
    "time"
    "github.com/Trevorcohen16/procuraos/backend/internal/supplier"
    "github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
)

func (s *Service) listSupplierDocuments(w http.ResponseWriter, r *http.Request) {
    userID, _ := r.Context().Value(userIDContextKey).(string)
    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
    defer cancel()
    items, err := supplier.ListDocuments(ctx, s.pool, userID, r.PathValue("orgID"), r.PathValue("supplierID"))
    if err != nil {
        switch {
        case errors.Is(err, supplier.ErrInvalidInput): http.Error(w, "Invalid supplier document request", http.StatusBadRequest)
        case errors.Is(err, tenantdb.ErrOrganizationAccessDenied): http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
        default: http.Error(w, "Unable to list supplier documents", http.StatusServiceUnavailable)
        }
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-store")
    _ = json.NewEncoder(w).Encode(map[string]any{"documents": items})
}

func (s *Service) verifySupplierDocument(w http.ResponseWriter, r *http.Request) {
    userID, _ := r.Context().Value(userIDContextKey).(string)
    var input struct {
        Status string `json:"status"`
        Note string `json:"note"`
    }
    decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10))
    decoder.DisallowUnknownFields()
    if err := decoder.Decode(&input); err != nil {
        http.Error(w, "Invalid supplier document verification request", http.StatusBadRequest)
        return
    }
    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
    defer cancel()
    err := supplier.VerifyDocument(ctx, s.pool, supplier.VerifyDocumentInput{
        ActorUserID: userID, OrganizationID: r.PathValue("orgID"),
        SupplierID: r.PathValue("supplierID"), DocumentID: r.PathValue("documentID"),
        Status: input.Status, Note: input.Note,
    })
    if err != nil {
        switch {
        case errors.Is(err, supplier.ErrInvalidInput): http.Error(w, "Invalid verification status or note", http.StatusBadRequest)
        case errors.Is(err, supplier.ErrDocumentForbidden): http.Error(w, "Supplier verification permission required", http.StatusForbidden)
        case errors.Is(err, supplier.ErrDocumentNotFound): http.Error(w, "Supplier document not found", http.StatusNotFound)
        case errors.Is(err, tenantdb.ErrOrganizationAccessDenied): http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
        default: http.Error(w, "Unable to verify supplier document", http.StatusServiceUnavailable)
        }
        return
    }
    w.WriteHeader(http.StatusNoContent)
}