package supplier

import (
	"strings"
	"testing"
)

func TestNewDocumentObjectKey(t *testing.T) {
	const organizationID = "8a6f2f2a-1b8e-4f1e-a2f1-9e7f5f6d1234"
	const supplierID = "9b7a3f3b-2c9f-4a2f-b3a2-8f6e4e5c2345"

	first, err := NewDocumentObjectKey(organizationID, supplierID)
	if err != nil {
		t.Fatalf("NewDocumentObjectKey() error = %v", err)
	}
	second, err := NewDocumentObjectKey(organizationID, supplierID)
	if err != nil {
		t.Fatalf("second NewDocumentObjectKey() error = %v", err)
	}
	if first == second {
		t.Fatal("generated object keys must be unpredictable and unique")
	}
	if !validDocumentObjectKey(first, organizationID, supplierID) {
		t.Fatalf("generated object key %q does not satisfy document namespace validation", first)
	}
	objectID := strings.TrimPrefix(first, organizationID+"/"+supplierID+"/")
	if len(objectID) != 48 {
		t.Fatalf("generated object identifier length = %d, want 48 hex characters", len(objectID))
	}
}

func TestNewDocumentObjectKeyRejectsUnsafeNamespaces(t *testing.T) {
	tests := []struct {
		name     string
		org      string
		supplier string
	}{
		{name: "empty organization", org: "", supplier: "supplier-1"},
		{name: "empty supplier", org: "org-1", supplier: ""},
		{name: "organization traversal", org: "../other", supplier: "supplier-1"},
		{name: "supplier path separator", org: "org-1", supplier: "supplier/other"},
		{name: "backslash", org: "org-1", supplier: "supplier\\other"},
		{name: "whitespace", org: "org 1", supplier: "supplier-1"},
		{name: "dot segment", org: ".", supplier: "supplier-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if key, err := NewDocumentObjectKey(tt.org, tt.supplier); err == nil {
				t.Fatalf("NewDocumentObjectKey() = %q, want ErrInvalidInput", key)
			}
		})
	}
}
