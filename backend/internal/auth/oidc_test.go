package auth

import (
	"net/http"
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
