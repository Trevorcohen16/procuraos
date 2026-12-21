package supplier

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

var ErrInvalidStoredObject = errors.New("private object store returned invalid object metadata")

// StoredObject describes bytes accepted by a private object store. The digest
// must be computed from the actual stream, never copied from client metadata.
type StoredObject struct {
	Size   int64
	SHA256 [32]byte
}

// ObjectStore is the narrow boundary for private supplier-document storage.
// Implementations must keep objects private, enforce maxBytes while streaming,
// validate the stored byte count, and calculate SHA-256 from the received bytes.
// Signed/public URLs deliberately are not part of this interface.
type ObjectStore interface {
	Put(ctx context.Context, key string, body io.Reader, maxBytes int64, contentType string) (StoredObject, error)
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// NewDocumentObjectKey creates an unpredictable, namespaced object key. The
// returned key is safe to persist as metadata but must never be exposed to clients.
func NewDocumentObjectKey(organizationID, supplierID string) (string, error) {
	if !validObjectNamespaceSegment(organizationID) || !validObjectNamespaceSegment(supplierID) {
		return "", ErrInvalidInput
	}
	var random [24]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate supplier document object key: %w", err)
	}
	return organizationID + "/" + supplierID + "/" + hex.EncodeToString(random[:]), nil
}


// validateStoredObject rejects empty, oversized, or unhashed objects returned by
// an ObjectStore implementation before metadata can be committed to PostgreSQL.
func validateStoredObject(object StoredObject) error {
	if object.Size < 1 || object.Size > 25*1024*1024 || object.SHA256 == ([32]byte{}) {
		return ErrInvalidStoredObject
	}
	return nil
}

// validObjectNamespaceSegment ensures identifiers cannot introduce additional
// path components before an ObjectStore implementation receives the key.
func validObjectNamespaceSegment(value string) bool {
	if value == "" || value == "." || value == ".." || len(value) > 128 {
		return false
	}
	for _, r := range value {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
