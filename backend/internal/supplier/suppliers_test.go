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
