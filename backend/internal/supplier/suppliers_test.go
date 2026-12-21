package supplier

import (
	"errors"
	"testing"
)

func TestValidateSupplierInput(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateInput
		wantErr bool
	}{
		{name: "valid minimal", input: CreateInput{Name: "Office Supplies Ltd"}},
		{name: "valid contacts", input: CreateInput{Name: "Vendor", Email: "sales@example.com", Website: "https://example.com"}},
		{name: "missing name", input: CreateInput{Email: "sales@example.com"}, wantErr: true},
		{name: "invalid email", input: CreateInput{Name: "Vendor", Email: "not-an-email"}, wantErr: true},
		{name: "invalid website scheme", input: CreateInput{Name: "Vendor", Website: "javascript:alert(1)"}, wantErr: true},
		{name: "oversized name", input: CreateInput{Name: string(make([]byte, 201))}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(tt.input)
			if tt.wantErr && !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("validate() error = %v, want ErrInvalidInput", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validate() error = %v, want nil", err)
			}
		})
	}
}

func TestValidSupplierStatus(t *testing.T) {
	for _, status := range []string{"pending", "active", "suspended", "rejected"} {
		if !validStatus(status) {
			t.Errorf("validStatus(%q) = false, want true", status)
		}
	}
	for _, status := range []string{"", "deleted", "ACTIVE", "approved"} {
		if validStatus(status) {
			t.Errorf("validStatus(%q) = true, want false", status)
		}
	}
}

func TestValidateSupplierContact(t *testing.T) {
	tests := []struct {
		name, contactName, title, email, phone string
		wantErr                                bool
	}{
		{name: "valid minimal", contactName: "Jane Doe"},
		{name: "valid email", contactName: "Jane Doe", email: "jane@example.com"},
		{name: "missing name", email: "jane@example.com", wantErr: true},
		{name: "invalid email", contactName: "Jane Doe", email: "not-an-email", wantErr: true},
		{name: "oversized title", contactName: "Jane Doe", title: string(make([]byte, 121)), wantErr: true},
		{name: "oversized phone", contactName: "Jane Doe", phone: string(make([]byte, 51)), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateContact(tt.contactName, tt.title, tt.email, tt.phone)
			if tt.wantErr && !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("validateContact() error = %v, want ErrInvalidInput", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateContact() error = %v, want nil", err)
			}
		})
	}
}

func TestValidDocumentObjectKey(t *testing.T) {
	const orgID = "org-123"
	const supplierID = "supplier-456"
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "opaque key", key: "org-123/supplier-456/doc-test-object", want: true},
		{name: "underscore and hyphen", key: "org-123/supplier-456/Abc_123-x", want: true},
		{name: "missing object id", key: "org-123/supplier-456/", want: false},
		{name: "nested path", key: "org-123/supplier-456/folder/file", want: false},
		{name: "traversal", key: "org-123/supplier-456/../secret", want: false},
		{name: "dot segment", key: "org-123/supplier-456/..", want: false},
		{name: "url", key: "https://example.com/file", want: false},
		{name: "wrong tenant", key: "other/supplier-456/doc", want: false},
		{name: "wrong supplier", key: "org-123/other/doc", want: false},
		{name: "space", key: "org-123/supplier-456/my file", want: false},
		{name: "backslash", key: "org-123/supplier-456/..\\secret", want: false},
		{name: "control character", key: "org-123/supplier-456/doc\nname", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validDocumentObjectKey(tt.key, orgID, supplierID); got != tt.want {
				t.Fatalf("validDocumentObjectKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidDocumentMetadataValues(t *testing.T) {
	for _, value := range []string{"registration", "tax", "insurance", "banking", "certification", "other"} {
		if !validDocumentType(value) {
			t.Errorf("validDocumentType(%q) = false", value)
		}
	}
	for _, value := range []string{"application/pdf", "image/jpeg", "image/png"} {
		if !validDocumentContentType(value) {
			t.Errorf("validDocumentContentType(%q) = false", value)
		}
	}
	if validDocumentType("executable") || validDocumentContentType("text/html") {
		t.Fatal("unexpected document type or content type accepted")
	}
}


func TestNewDocumentObjectKey(t *testing.T) {
	const orgID = "org-123"
	const supplierID = "supplier-456"
	first, err := NewDocumentObjectKey(orgID, supplierID)
	if err != nil {
		t.Fatalf("NewDocumentObjectKey() error = %v", err)
	}
	second, err := NewDocumentObjectKey(orgID, supplierID)
	if err != nil {
		t.Fatalf("NewDocumentObjectKey() second error = %v", err)
	}
	if first == second {
		t.Fatal("generated object keys must be unique")
	}
	if !validDocumentObjectKey(first, orgID, supplierID) {
		t.Fatalf("generated key %q is not a valid document object key", first)
	}
	for _, invalid := range []string{"", "../org", "org/child", "supplier\\\\child"} {
		if _, err := NewDocumentObjectKey(invalid, supplierID); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("NewDocumentObjectKey(%q, ...) error = %v, want ErrInvalidInput", invalid, err)
		}
	}
}

func TestValidateStoredObject(t *testing.T) {
	valid := StoredObject{Size: 12, SHA256: [32]byte{1}}
	if err := validateStoredObject(valid); err != nil {
		t.Fatalf("validateStoredObject(valid) error = %v", err)
	}
	tests := []struct {
		name   string
		object StoredObject
	}{
		{name: "empty", object: StoredObject{SHA256: [32]byte{1}}},
		{name: "missing digest", object: StoredObject{Size: 12}},
		{name: "oversized", object: StoredObject{Size: 25*1024*1024 + 1, SHA256: [32]byte{1}}},
		{name: "negative size", object: StoredObject{Size: -1, SHA256: [32]byte{1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateStoredObject(tt.object); !errors.Is(err, ErrInvalidStoredObject) {
				t.Fatalf("validateStoredObject() error = %v, want ErrInvalidStoredObject", err)
			}
		})
	}
}
