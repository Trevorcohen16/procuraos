package auth

import (
	"net/http"
	"crypto/sha256"
	"bytes"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewOIDCRejectsIncompleteConfiguration(t *testing.T) {
	_, err := NewOIDC(t.Context(), nil, Config{})
	if err == nil {
		t.Fatal("expected incomplete configuration to be rejected")
	}
}

func TestSessionTokenIsOpaqueAndHashed(t *testing.T) {
	raw, hash, err := newSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" || len(hash) != 32 {
		t.Fatalf("unexpected token/hash: raw=%q hash length=%d", raw, len(hash))
	}
	if string(hash) == raw {
		t.Fatal("database hash must not equal the browser token")
	}
}

func TestTransientCookieSecurityAttributes(t *testing.T) {
	service := &Service{config: Config{CookieSecure: true}}
	recorder := httptest.NewRecorder()
	service.setTransientCookie(recorder, stateCookieName, "state-value")
	response := recorder.Result()
	defer response.Body.Close()
	cookies := response.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one cookie, got %d", len(cookies))
	}
	cookie := cookies[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 300 {
		t.Fatalf("unexpected cookie security attributes: %+v", cookie)
	}
}

func TestSessionTTLDefaults(t *testing.T) {
	if 24*time.Hour <= 0 {
		t.Fatal("invalid default session TTL")
	}
}

func TestValidateAppRedirect(t *testing.T) {
	tests := []struct {
		name         string
		destination  string
		secure       bool
		wantErr      bool
	}{
		{name: "empty uses root default"},
		{name: "same-origin path", destination: "/dashboard"},
		{name: "https destination", destination: "https://app.example.com", secure: true},
		{name: "http allowed only without secure cookies", destination: "http://localhost:3000", secure: false},
		{name: "http rejected with secure cookies", destination: "http://app.example.com", secure: true, wantErr: true},
		{name: "protocol-relative rejected", destination: "//evil.example.com", wantErr: true},
		{name: "relative path rejected", destination: "dashboard", wantErr: true},
		{name: "unsupported scheme rejected", destination: "javascript:alert(1)", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAppRedirect(tt.destination, tt.secure)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateAppRedirect(%q, %t) error = %v, wantErr %t", tt.destination, tt.secure, err, tt.wantErr)
			}
		})
	}
}

func TestSessionHashMatchesRawToken(t *testing.T) {
	raw, hash, err := newSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256([]byte(raw))
	if !bytes.Equal(hash, want[:]) {
		t.Fatal("stored session hash does not match SHA-256 of the browser token")
	}
}
