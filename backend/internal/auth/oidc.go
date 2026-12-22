// Package auth implements OIDC authentication and opaque server-side sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/authorization"
	"github.com/Trevorcohen16/procuraos/backend/internal/organization"
	"github.com/Trevorcohen16/procuraos/backend/internal/supplier"
	"github.com/Trevorcohen16/procuraos/backend/internal/tenantdb"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

const (
	stateCookieName    = "procuraos_oidc_state"
	nonceCookieName    = "procuraos_oidc_nonce"
	verifierCookieName = "procuraos_oidc_verifier"
	defaultSessionName = "procuraos_session"
)

type Config struct {
	IssuerURL     string
	ClientID      string
	ClientSecret  string
	RedirectURL   string
	AppBaseURL    string
	SessionCookie string
	SessionTTL    time.Duration
	CookieSecure  bool
}

type Service struct {
	pool     *pgxpool.Pool
	provider *oidc.Provider
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
	config   Config
}

type identityClaims struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Nonce         string `json:"nonce"`
}

type contextKey string

const userIDContextKey contextKey = "procuraos_user_id"

func NewOIDC(ctx context.Context, pool *pgxpool.Pool, config Config) (*Service, error) {
	config.IssuerURL = strings.TrimSpace(config.IssuerURL)
	config.ClientID = strings.TrimSpace(config.ClientID)
	config.RedirectURL = strings.TrimSpace(config.RedirectURL)
	if config.IssuerURL == "" || config.ClientID == "" || config.ClientSecret == "" || config.RedirectURL == "" {
		return nil, errors.New("OIDC issuer, client ID, client secret and redirect URL are required")
	}
	if pool == nil {
		return nil, errors.New("OIDC requires a database pool")
	}
	if err := validateAppRedirect(config.AppBaseURL, config.CookieSecure); err != nil {
		return nil, fmt.Errorf("invalid application redirect configuration: %w", err)
	}
	if config.SessionCookie == "" {
		config.SessionCookie = defaultSessionName
	}
	if config.SessionTTL <= 0 {
		config.SessionTTL = 24 * time.Hour
	}
	provider, err := oidc.NewProvider(ctx, config.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider: %w", err)
	}
	oauthConfig := oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  config.RedirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
	return &Service{
		pool:     pool,
		provider: provider,
		oauth:    oauthConfig,
		verifier: provider.Verifier(&oidc.Config{ClientID: config.ClientID}),
		config:   config,
	}, nil
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/login", s.login)
	mux.HandleFunc("GET /auth/callback", s.callback)
	mux.HandleFunc("POST /auth/logout", s.logout)
	mux.Handle("GET /auth/me", s.requireSession(http.HandlerFunc(s.me)))
	mux.Handle("GET /organizations", s.requireSession(http.HandlerFunc(s.listOrganizations)))
	mux.Handle("POST /organizations", s.requireSession(http.HandlerFunc(s.createOrganization)))
	mux.Handle("GET /organizations/{orgID}/memberships", s.requireSession(s.requireOrganizationPermission(authorization.MembersRead, http.HandlerFunc(s.listMemberships))))
	mux.Handle("POST /organizations/{orgID}/invitations", s.requireSession(s.requireOrganizationPermission(authorization.MembersManage, http.HandlerFunc(s.createInvitation))))
	mux.Handle("GET /organizations/{orgID}/invitations", s.requireSession(s.requireOrganizationPermission(authorization.MembersManage, http.HandlerFunc(s.listInvitations))))
	mux.Handle("DELETE /organizations/{orgID}/invitations/{invitationID}", s.requireSession(s.requireOrganizationPermission(authorization.MembersManage, http.HandlerFunc(s.revokeInvitation))))
	mux.Handle("POST /invitations/accept", s.requireSession(http.HandlerFunc(s.acceptInvitation)))
	mux.Handle("PATCH /organizations/{orgID}/memberships/{memberID}", s.requireSession(s.requireOrganizationPermission(authorization.MembersManage, http.HandlerFunc(s.updateMembership))))
	mux.Handle("GET /organizations/{orgID}/purchase-requests", s.requireSession(s.requireOrganizationPermission(authorization.RequestsRead, http.HandlerFunc(s.listPurchaseRequests))))
	mux.Handle("POST /organizations/{orgID}/purchase-requests", s.requireSession(s.requireOrganizationPermission(authorization.RequestsCreate, http.HandlerFunc(s.createPurchaseRequest))))
	mux.Handle("POST /organizations/{orgID}/purchase-requests/{requestID}/submit", s.requireSession(s.requireOrganizationPermission(authorization.RequestsCreate, http.HandlerFunc(s.submitPurchaseRequest))))
	mux.Handle("POST /organizations/{orgID}/purchase-requests/{requestID}/cancel", s.requireSession(s.requireOrganizationPermission(authorization.RequestsCreate, http.HandlerFunc(s.cancelPurchaseRequest))))
	mux.Handle("GET /organizations/{orgID}/suppliers", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersRead, http.HandlerFunc(s.listSuppliers))))
	mux.Handle("POST /organizations/{orgID}/suppliers", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersManage, http.HandlerFunc(s.createSupplier))))
	mux.Handle("PATCH /organizations/{orgID}/suppliers/{supplierID}", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersManage, http.HandlerFunc(s.updateSupplier))))
	mux.Handle("GET /organizations/{orgID}/suppliers/{supplierID}/contacts", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersRead, http.HandlerFunc(s.listSupplierContacts))))
	mux.Handle("POST /organizations/{orgID}/suppliers/{supplierID}/contacts", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersManage, http.HandlerFunc(s.createSupplierContact))))
	mux.Handle("PATCH /organizations/{orgID}/suppliers/{supplierID}/contacts/{contactID}", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersManage, http.HandlerFunc(s.updateSupplierContact))))
	mux.Handle("DELETE /organizations/{orgID}/suppliers/{supplierID}/contacts/{contactID}", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersManage, http.HandlerFunc(s.deleteSupplierContact))))
	mux.Handle("GET /organizations/{orgID}/suppliers/{supplierID}/documents", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersRead, http.HandlerFunc(s.listSupplierDocuments))))
	mux.Handle("PATCH /organizations/{orgID}/suppliers/{supplierID}/documents/{documentID}/verification", s.requireSession(s.requireOrganizationPermission(authorization.SuppliersVerify, http.HandlerFunc(s.verifySupplierDocument))))
	return mux
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	state, err := randomToken(32)
	if err != nil {
		http.Error(w, "Unable to start sign-in", http.StatusInternalServerError)
		return
	}
	nonce, err := randomToken(32)
	if err != nil {
		http.Error(w, "Unable to start sign-in", http.StatusInternalServerError)
		return
	}
	verifier := oauth2.GenerateVerifier()
	s.setTransientCookie(w, stateCookieName, state)
	s.setTransientCookie(w, nonceCookieName, nonce)
	s.setTransientCookie(w, verifierCookieName, verifier)
	http.Redirect(w, r, s.oauth.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.S256ChallengeOption(verifier),
	), http.StatusFound)
}

func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	if providerError := r.URL.Query().Get("error"); providerError != "" {
		s.clearTransientCookies(w)
		http.Error(w, "Identity provider sign-in was not completed", http.StatusUnauthorized)
		return
	}
	stateCookie, err := r.Cookie(stateCookieName)
	if err != nil || !constantEqual(stateCookie.Value, r.URL.Query().Get("state")) {
		s.clearTransientCookies(w)
		http.Error(w, "Invalid sign-in state", http.StatusBadRequest)
		return
	}
	nonceCookie, nonceErr := r.Cookie(nonceCookieName)
	verifierCookie, verifierErr := r.Cookie(verifierCookieName)
	if nonceErr != nil || verifierErr != nil {
		s.clearTransientCookies(w)
		http.Error(w, "Sign-in session expired; please try again", http.StatusBadRequest)
		return
	}
	s.clearTransientCookies(w)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	token, err := s.oauth.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifierCookie.Value))
	if err != nil {
		http.Error(w, "Unable to complete sign-in", http.StatusUnauthorized)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		http.Error(w, "Identity provider did not return an ID token", http.StatusUnauthorized)
		return
	}
	idToken, err := s.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		http.Error(w, "Identity token verification failed", http.StatusUnauthorized)
		return
	}
	var claims identityClaims
	if err := idToken.Claims(&claims); err != nil {
		http.Error(w, "Unable to read identity claims", http.StatusUnauthorized)
		return
	}
	if claims.Subject == "" || !claims.EmailVerified || strings.TrimSpace(claims.Email) == "" ||
		!constantEqual(claims.Nonce, nonceCookie.Value) {
		http.Error(w, "Identity provider account is missing required verified claims", http.StatusForbidden)
		return
	}

	userID, err := s.resolveIdentity(ctx, idToken.Issuer, claims)
	if err != nil {
		http.Error(w, "Unable to provision your ProcuraOS account", http.StatusConflict)
		return
	}
	rawSession, sessionHash, err := newSessionToken()
	if err != nil {
		http.Error(w, "Unable to create sign-in session", http.StatusInternalServerError)
		return
	}
	expiresAt := time.Now().Add(s.config.SessionTTL)
	if err := s.createSession(ctx, userID, sessionHash, expiresAt); err != nil {
		http.Error(w, "Unable to create sign-in session", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.config.SessionCookie, Value: rawSession, Path: "/", HttpOnly: true,
		Secure: s.config.CookieSecure, SameSite: http.SameSiteLaxMode,
		Expires: expiresAt, MaxAge: int(s.config.SessionTTL.Seconds()),
	})
	destination := s.config.AppBaseURL
	if destination == "" {
		destination = "/"
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (s *Service) resolveIdentity(ctx context.Context, issuer string, claims identityClaims) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, `
		SELECT set_config('app.oidc_issuer', $1, true),
		       set_config('app.oidc_subject', $2, true)
	`, issuer, claims.Subject); err != nil {
		return "", err
	}
	// Serialize first-login provisioning for this exact issuer/subject pair.
	lockKey := sha256.Sum256([]byte(issuer + "\n" + claims.Subject))
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, hex.EncodeToString(lockKey[:])); err != nil {
		return "", err
	}
	var userID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE oidc_issuer = $1 AND oidc_subject = $2`,
		issuer, claims.Subject).Scan(&userID)
	if err == nil {
		return userID, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	userID, err = newUUID()
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(claims.Name)
	if name == "" {
		name = claims.Email
	}
	if _, err = tx.Exec(ctx, `SELECT set_config('app.user_id', $1, true)`, userID); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, full_name, avatar_url, email_verified_at, oidc_issuer, oidc_subject)
		VALUES ($1::uuid, $2, $3, nullif($4, ''), now(), $5, $6)
	`, userID, strings.ToLower(strings.TrimSpace(claims.Email)), name, claims.Picture, issuer, claims.Subject)
	if err != nil {
		return "", err
	}
	return userID, tx.Commit(ctx)
}

func (s *Service) createSession(ctx context.Context, userID string, tokenHash []byte, expiresAt time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id', $1, true)`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth_sessions (user_id, token_hash, expires_at) VALUES ($1::uuid, $2, $3)`,
		userID, tokenHash, expiresAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(s.config.SessionCookie)
		if err != nil || cookie.Value == "" {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		hash := sha256.Sum256([]byte(cookie.Value))
		tx, err := s.pool.Begin(r.Context())
		if err != nil {
			http.Error(w, "Authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		defer func() { _ = tx.Rollback(r.Context()) }()
		if _, err := tx.Exec(r.Context(), `SELECT set_config('app.session_token_hash', $1, true)`, hex.EncodeToString(hash[:])); err != nil {
			http.Error(w, "Authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		var userID string
		err = tx.QueryRow(r.Context(), `
			SELECT user_id::text FROM auth_sessions
			WHERE token_hash = decode($1, 'hex') AND revoked_at IS NULL AND expires_at > now()
		`, hex.EncodeToString(hash[:])).Scan(&userID)
		if err != nil {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		if _, err := tx.Exec(r.Context(), `SELECT set_config('app.user_id', $1, true)`, userID); err != nil {
			http.Error(w, "Authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			http.Error(w, "Authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

var errPermissionDenied = errors.New("organization permission denied")

// requireOrganizationPermission loads the active member's role from PostgreSQL
// for every request. It never trusts a role supplied by the browser or token.
func (s *Service) requireOrganizationPermission(permission authorization.Permission, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(userIDContextKey).(string)
		organizationID := r.PathValue("orgID")
		if userID == "" || organizationID == "" {
			http.Error(w, "Organization context is required", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		err := tenantdb.WithVerifiedOrganizationTransaction(ctx, s.pool, userID, organizationID, func(tx pgx.Tx) error {
			var role string
			if err := tx.QueryRow(ctx, `
				SELECT role
				FROM organization_memberships
				WHERE organization_id = $1::uuid
				  AND user_id = $2::uuid
				  AND status = 'active'
			`, organizationID, userID).Scan(&role); err != nil {
				return err
			}
			if !authorization.HasPermission(role, permission) {
				return errPermissionDenied
			}
			return nil
		})
		if errors.Is(err, tenantdb.ErrOrganizationAccessDenied) || errors.Is(err, errPermissionDenied) {
			http.Error(w, "You do not have permission to perform this action", http.StatusForbidden)
			return
		}
		if err != nil {
			http.Error(w, "Unable to verify organization permissions", http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"user_id": userID})
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	var revokeErr error
	cookie, err := r.Cookie(s.config.SessionCookie)
	if err == nil && cookie.Value != "" {
		hash := sha256.Sum256([]byte(cookie.Value))
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		tx, txErr := s.pool.Begin(ctx)
		if txErr == nil {
			_, txErr = tx.Exec(ctx, `SELECT set_config('app.session_token_hash', $1, true)`, hex.EncodeToString(hash[:]))
			if txErr == nil {
				_, txErr = tx.Exec(ctx, `
					UPDATE auth_sessions SET revoked_at = now()
					WHERE token_hash = decode($1, 'hex') AND revoked_at IS NULL
				`, hex.EncodeToString(hash[:]))
			}
			if txErr == nil {
				txErr = tx.Commit(ctx)
			} else {
				_ = tx.Rollback(ctx)
			}
		}
		cancel()
		revokeErr = txErr
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.config.SessionCookie, Value: "", Path: "/", HttpOnly: true,
		Secure: s.config.CookieSecure, SameSite: http.SameSiteLaxMode,
		MaxAge: -1, Expires: time.Unix(1, 0),
	})
	if revokeErr != nil {
		http.Error(w, "Unable to safely end session; please retry", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// validateAppRedirect rejects malformed or unsafe post-login destinations at startup,
// before an identity can be provisioned or a session can be issued.
func validateAppRedirect(destination string, secureCookies bool) error {
	if strings.TrimSpace(destination) == "" {
		return nil
	}
	parsed, err := url.Parse(destination)
	if err != nil {
		return err
	}
	if parsed.IsAbs() {
		if parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			return errors.New("absolute redirect must use HTTP or HTTPS and include a host")
		}
		if secureCookies && parsed.Scheme != "https" {
			return errors.New("secure cookies require an HTTPS application redirect")
		}
		return nil
	}
	if parsed.Host != "" || !strings.HasPrefix(destination, "/") || strings.HasPrefix(destination, "//") {
		return errors.New("relative redirect must be a same-origin absolute path")
	}
	return nil
}

func (s *Service) setTransientCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/auth", HttpOnly: true, Secure: s.config.CookieSecure,
		SameSite: http.SameSiteLaxMode, MaxAge: 300,
	})
}

func (s *Service) clearTransientCookies(w http.ResponseWriter) {
	for _, name := range []string{stateCookieName, nonceCookieName, verifierCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: "", Path: "/auth", HttpOnly: true, Secure: s.config.CookieSecure,
			SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0),
		})
	}
}

func randomToken(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func newSessionToken() (string, []byte, error) {
	raw, err := randomToken(32)
	if err != nil {
		return "", nil, err
	}
	hash := sha256.Sum256([]byte(raw))
	return raw, hash[:], nil
}

func newUUID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		value[0:4], value[4:6], value[6:8], value[8:10], value[10:16]), nil
}

func constantEqual(a, b string) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (s *Service) listOrganizations(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	items, err := organization.ListForUser(ctx, s.pool, userID)
	if err != nil {
		http.Error(w, "Unable to list your organizations", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"organizations": items})
}

func (s *Service) createOrganization(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type"))), "application/json") {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	userID, _ := r.Context().Value(userIDContextKey).(string)
	if userID == "" {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var input struct {
		Name            string `json:"name"`
		LegalName       string `json:"legal_name"`
		CountryCode     string `json:"country_code"`
		DefaultCurrency string `json:"default_currency"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Invalid organization details", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Request body must contain exactly one JSON object", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	created, err := organization.Create(ctx, s.pool, organization.CreateInput{
		UserID: userID, Name: input.Name, LegalName: input.LegalName,
		CountryCode: input.CountryCode, DefaultCurrency: input.DefaultCurrency,
	})
	if err != nil {
		if errors.Is(err, organization.ErrMissingName) ||
			errors.Is(err, organization.ErrInvalidSlug) ||
			errors.Is(err, organization.ErrInvalidCurrency) ||
			errors.Is(err, organization.ErrInvalidCountry) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Unable to create organization", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

func (s *Service) listMemberships(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	items, err := organization.ListMemberships(ctx, s.pool, userID, r.PathValue("orgID"))
	if err != nil {
		if errors.Is(err, tenantdb.ErrOrganizationAccessDenied) {
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
			return
		}
		http.Error(w, "Unable to list organization members", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"memberships": items})
}

func (s *Service) listSuppliers(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	items, err := supplier.List(ctx, s.pool, userID, r.PathValue("orgID"))
	if err != nil {
		if errors.Is(err, tenantdb.ErrOrganizationAccessDenied) {
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
			return
		}
		http.Error(w, "Unable to list suppliers", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"suppliers": items})
}

func (s *Service) createSupplier(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Name               string `json:"name"`
		RegistrationNumber string `json:"registration_number"`
		TaxNumber          string `json:"tax_number"`
		Email              string `json:"email"`
		Phone              string `json:"phone"`
		Website            string `json:"website"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid supplier request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	item, err := supplier.Create(ctx, s.pool, supplier.CreateInput{
		ActorUserID: userID, OrganizationID: r.PathValue("orgID"),
		Name: input.Name, RegistrationNumber: input.RegistrationNumber,
		TaxNumber: input.TaxNumber, Email: input.Email, Phone: input.Phone, Website: input.Website,
	})
	if err != nil {
		if errors.Is(err, supplier.ErrInvalidInput) {
			http.Error(w, "Supplier details are invalid", http.StatusBadRequest)
			return
		}
		if errors.Is(err, tenantdb.ErrOrganizationAccessDenied) {
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
			return
		}
		http.Error(w, "Unable to create supplier", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(item)
}

func (s *Service) listSupplierContacts(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	items, err := supplier.ListContacts(ctx, s.pool, userID, r.PathValue("orgID"), r.PathValue("supplierID"))
	if err != nil {
		if errors.Is(err, tenantdb.ErrOrganizationAccessDenied) {
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
			return
		}
		http.Error(w, "Unable to list supplier contacts", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"contacts": items})
}

func (s *Service) createSupplierContact(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Name      string `json:"name"`
		Title     string `json:"title"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		IsPrimary bool   `json:"is_primary"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid supplier contact", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	item, err := supplier.CreateContact(ctx, s.pool, supplier.CreateContactInput{
		ActorUserID: userID, OrganizationID: r.PathValue("orgID"),
		SupplierID: r.PathValue("supplierID"), Name: input.Name,
		Title: input.Title, Email: input.Email, Phone: input.Phone, IsPrimary: input.IsPrimary,
	})
	if err != nil {
		switch {
		case errors.Is(err, supplier.ErrInvalidInput):
			http.Error(w, "Supplier contact details are invalid", http.StatusBadRequest)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
		case errors.Is(err, supplier.ErrSupplierNotFound):
			http.Error(w, "Supplier not found", http.StatusNotFound)
		case errors.Is(err, supplier.ErrPrimaryContactExists):
			http.Error(w, "This supplier already has a primary contact", http.StatusConflict)
		default:
			http.Error(w, "Unable to create supplier contact", http.StatusServiceUnavailable)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(item)
}

func (s *Service) updateSupplier(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Name               string `json:"name"`
		RegistrationNumber string `json:"registration_number"`
		TaxNumber          string `json:"tax_number"`
		Email              string `json:"email"`
		Phone              string `json:"phone"`
		Website            string `json:"website"`
		Status             string `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid supplier update", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	item, err := supplier.Update(ctx, s.pool, supplier.UpdateInput{
		ActorUserID: userID, OrganizationID: r.PathValue("orgID"),
		SupplierID: r.PathValue("supplierID"), Name: input.Name,
		RegistrationNumber: input.RegistrationNumber, TaxNumber: input.TaxNumber,
		Email: input.Email, Phone: input.Phone, Website: input.Website, Status: input.Status,
	})
	if err != nil {
		switch {
		case errors.Is(err, supplier.ErrInvalidInput):
			http.Error(w, "Supplier details or status are invalid", http.StatusBadRequest)
		case errors.Is(err, supplier.ErrSupplierNotFound):
			http.Error(w, "Supplier not found", http.StatusNotFound)
		case errors.Is(err, supplier.ErrSupplierStatusForbidden):
			http.Error(w, "You are not allowed to verify or change supplier status", http.StatusForbidden)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
		default:
			http.Error(w, "Unable to update supplier", http.StatusServiceUnavailable)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

func (s *Service) updateMembership(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Role   string `json:"role"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid membership update", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	membership, err := organization.UpdateMembership(ctx, s.pool, organization.UpdateMembershipInput{
		ActorUserID: userID, OrganizationID: r.PathValue("orgID"),
		MemberUserID: r.PathValue("memberID"), Role: input.Role, Status: input.Status,
	})
	if err != nil {
		switch {
		case errors.Is(err, organization.ErrMembershipForbidden):
			http.Error(w, "You are not allowed to manage this membership", http.StatusForbidden)
		case errors.Is(err, organization.ErrLastActiveOwner):
			http.Error(w, "The organization must retain at least one active owner", http.StatusConflict)
		case errors.Is(err, organization.ErrMembershipNotFound):
			http.Error(w, "Organization membership not found", http.StatusNotFound)
		case errors.Is(err, organization.ErrInvalidMembershipChange):
			http.Error(w, "Invalid membership role or status", http.StatusBadRequest)
		default:
			http.Error(w, "Unable to update organization membership", http.StatusBadRequest)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(membership)
}

// createInvitation is authenticated and derives the actor exclusively from
// the verified server-side session context. The token is returned once over
// the authenticated HTTPS API until an email delivery provider is configured.
func (s *Service) createInvitation(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid invitation request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	invitation, err := organization.CreateInvitation(ctx, s.pool, organization.CreateInvitationInput{
		ActorUserID: userID, OrganizationID: r.PathValue("orgID"),
		Email: input.Email, Role: input.Role,
	})
	if err != nil {
		switch {
		case errors.Is(err, organization.ErrInvitationForbidden):
			http.Error(w, "You are not allowed to invite members", http.StatusForbidden)
		case errors.Is(err, organization.ErrInvalidInviteRole):
			http.Error(w, "Invalid invitation role", http.StatusBadRequest)
		default:
			http.Error(w, "Unable to create invitation", http.StatusBadRequest)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": invitation.ID, "organization_id": invitation.OrganizationID,
		"email": invitation.Email, "role": invitation.Role,
		"expires_at": invitation.ExpiresAt, "token": invitation.Token,
	})
}

func (s *Service) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid invitation request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	org, err := organization.AcceptInvitation(ctx, s.pool, userID, input.Token)
	if err != nil {
		switch {
		case errors.Is(err, organization.ErrInvitationEmailMismatch):
			http.Error(w, "Sign in with the verified email address that received this invitation", http.StatusForbidden)
		case errors.Is(err, organization.ErrInvalidInvitation):
			http.Error(w, "Invitation is invalid, expired, revoked or already used", http.StatusGone)
		default:
			http.Error(w, "Unable to accept invitation", http.StatusBadRequest)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(org)
}

// listInvitations exposes invitation metadata to active organization owners/admins.
// The organization service never returns token hashes or raw invitation tokens.
func (s *Service) listInvitations(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	items, err := organization.ListInvitations(ctx, s.pool, userID, r.PathValue("orgID"))
	if err != nil {
		if errors.Is(err, organization.ErrInvitationForbidden) {
			http.Error(w, "You are not allowed to view organization invitations", http.StatusForbidden)
			return
		}
		http.Error(w, "Unable to list organization invitations", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"invitations": items})
}

// revokeInvitation revokes only pending invitations and records an audit event.
func (s *Service) revokeInvitation(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	err := organization.RevokeInvitation(ctx, s.pool, userID, r.PathValue("orgID"), r.PathValue("invitationID"))
	if err != nil {
		switch {
		case errors.Is(err, organization.ErrInvitationForbidden):
			http.Error(w, "You are not allowed to revoke organization invitations", http.StatusForbidden)
		case errors.Is(err, organization.ErrInvalidInvitation):
			http.Error(w, "Invitation is not pending or cannot be found", http.StatusConflict)
		default:
			http.Error(w, "Unable to revoke organization invitation", http.StatusBadRequest)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) updateSupplierContact(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	var input struct {
		Name      string `json:"name"`
		Title     string `json:"title"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		IsPrimary bool   `json:"is_primary"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid supplier contact", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	item, err := supplier.UpdateContact(ctx, s.pool, supplier.UpdateContactInput{
		ActorUserID: userID, OrganizationID: r.PathValue("orgID"), SupplierID: r.PathValue("supplierID"),
		ContactID: r.PathValue("contactID"), Name: input.Name, Title: input.Title, Email: input.Email,
		Phone: input.Phone, IsPrimary: input.IsPrimary,
	})
	if err != nil {
		switch {
		case errors.Is(err, supplier.ErrInvalidInput):
			http.Error(w, "Supplier contact details are invalid", http.StatusBadRequest)
		case errors.Is(err, supplier.ErrContactNotFound), errors.Is(err, supplier.ErrSupplierNotFound):
			http.Error(w, "Supplier contact not found", http.StatusNotFound)
		case errors.Is(err, supplier.ErrPrimaryContactExists):
			http.Error(w, "This supplier already has a primary contact", http.StatusConflict)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
		default:
			http.Error(w, "Unable to update supplier contact", http.StatusServiceUnavailable)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

func (s *Service) deleteSupplierContact(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(userIDContextKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	err := supplier.DeleteContact(ctx, s.pool, userID, r.PathValue("orgID"), r.PathValue("supplierID"), r.PathValue("contactID"))
	if err != nil {
		switch {
		case errors.Is(err, supplier.ErrInvalidInput):
			http.Error(w, "Invalid supplier contact", http.StatusBadRequest)
		case errors.Is(err, supplier.ErrContactNotFound), errors.Is(err, supplier.ErrSupplierNotFound):
			http.Error(w, "Supplier contact not found", http.StatusNotFound)
		case errors.Is(err, tenantdb.ErrOrganizationAccessDenied):
			http.Error(w, "You are not an active member of this organization", http.StatusForbidden)
		default:
			http.Error(w, "Unable to delete supplier contact", http.StatusServiceUnavailable)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
