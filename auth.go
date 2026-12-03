package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"website/layouts"
	"website/pages"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	sessionCookie    = "cpc_session"
	stateCookie      = "cpc_oauth"
	logoutHintCookie = "cpc_logout_hint"
	sessionLength    = 30 * 24 * time.Hour
)

type auth struct {
	endSessionURL string
	oauth         oauth2.Config
	verifier      *oidc.IDTokenVerifier
	secret        []byte
	allowed       []string
	secure        bool
	devUser       string
}

func newAuth(ctx context.Context, issuer, clientID, baseURL, secret string, allowed []string, secure bool) (*auth, error) {
	if len(secret) < 32 {
		return nil, errors.New("SESSION_SECRET must be at least 32 characters")
	}
	a := &auth{secret: []byte(secret), allowed: allowed, secure: secure}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("oidc provider %s: %w", issuer, err)
	}
	var metadata struct {
		EndSessionEndpoint string `json:"end_session_endpoint"`
	}
	if err := provider.Claims(&metadata); err != nil {
		return nil, fmt.Errorf("read logout endpoint: %w", err)
	}
	a.endSessionURL = metadata.EndSessionEndpoint
	a.verifier = provider.Verifier(&oidc.Config{ClientID: clientID})
	a.oauth = oauth2.Config{
		ClientID:    clientID,
		Endpoint:    provider.Endpoint(),
		RedirectURL: strings.TrimSuffix(baseURL, "/") + "/auth/callback",
		Scopes:      []string{oidc.ScopeOpenID, "email", "profile"},
	}
	return a, nil
}

func (a *auth) sign(value string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(value))
	return value + "|" + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (a *auth) unsign(signed string) (string, bool) {
	i := strings.LastIndex(signed, "|")
	if i < 0 {
		return "", false
	}
	value := signed[:i]
	return value, hmac.Equal([]byte(a.sign(value)), []byte(signed))
}

func (a *auth) user(r *http.Request) string {
	if a.devUser != "" {
		return a.devUser
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return ""
	}
	value, ok := a.unsign(string(raw))
	if !ok {
		return ""
	}
	email, expires, ok := strings.Cut(value, "|")
	if !ok {
		return ""
	}
	exp, err := strconv.ParseInt(expires, 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return ""
	}
	return email
}

func (a *auth) isAllowed(email string) bool {
	return slices.Contains(a.allowed, strings.ToLower(email))
}

func (a *auth) withAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if email := a.user(r); email != "" {
			r = r.WithContext(layouts.WithAccount(r.Context(), email))
		}
		next.ServeHTTP(w, r)
	})
}

func (a *auth) require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex")
		email := layouts.Account(r.Context())
		if email == "" {
			http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		if !a.isAllowed(email) {
			render(w, r, pages.AccountRecovery(facebookURL, "You can’t manage attendance with this account", "Sign in with a club advisor account to manage the roster and attendance.", "/auth/login?next="+url.QueryEscape(r.URL.RequestURI())), http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func randomString() string {
	b := make([]byte, 24)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	if a.devUser != "" {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	next := r.URL.Query().Get("next")
	if !strings.HasPrefix(next, "/admin") {
		next = "/admin"
	}
	a.authorize(w, r, next, "select_account")
}

func (a *auth) authorize(w http.ResponseWriter, r *http.Request, next, prompt string) {
	state, verifier := randomString(), oauth2.GenerateVerifier()
	http.SetCookie(w, &http.Cookie{
		Name: stateCookie, Value: base64.RawURLEncoding.EncodeToString([]byte(a.sign(state + "|" + verifier + "|" + next))),
		Path: "/auth/", MaxAge: 600, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, a.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", prompt)), http.StatusSeeOther)
}

func (a *auth) callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	recoverLogin := func(status int) {
		render(w, r, pages.AccountRecovery(facebookURL, "Sign in again", "This sign-in attempt could not be completed. Choose your club advisor account to continue.", "/auth/login"), status)
	}
	c, err := r.Cookie(stateCookie)
	if err != nil {
		recoverLogin(http.StatusBadRequest)
		return
	}
	raw, _ := base64.RawURLEncoding.DecodeString(c.Value)
	value, ok := a.unsign(string(raw))
	parts := strings.SplitN(value, "|", 3)
	if !ok || len(parts) != 3 || parts[0] != r.URL.Query().Get("state") {
		recoverLogin(http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: stateCookie, Path: "/auth/", MaxAge: -1})

	if parts[2] == "logout" && r.URL.Query().Get("error") != "" {
		destination := a.endSessionURL
		if r.URL.Query().Get("error") == "login_required" {
			destination = "/"
		}
		http.Redirect(w, r, destination, http.StatusSeeOther)
		return
	}
	tok, err := a.oauth.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(parts[1]))
	if err != nil {
		log.Printf("oauth exchange: %v", err)
		recoverLogin(http.StatusBadGateway)
		return
	}
	rawID, _ := tok.Extra("id_token").(string)
	idTok, err := a.verifier.Verify(r.Context(), rawID)
	if err != nil {
		log.Printf("id token: %v", err)
		recoverLogin(http.StatusBadGateway)
		return
	}
	if parts[2] == "logout" {
		a.finishLogout(w, r, rawID)
		return
	}
	var claims struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if err := idTok.Claims(&claims); err != nil || strings.TrimSpace(claims.Email) == "" {
		log.Printf("login refused for %q", claims.Email)
		recoverLogin(http.StatusForbidden)
		return
	}
	exp := time.Now().Add(sessionLength)
	session := a.sign(strings.ToLower(claims.Email) + "|" + strconv.FormatInt(exp.Unix(), 10))
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: base64.RawURLEncoding.EncodeToString([]byte(session)),
		Path: "/", Expires: exp, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode,
	})
	if a.endSessionURL != "" {
		http.SetCookie(w, &http.Cookie{Name: logoutHintCookie, Value: rawID, Path: "/auth/logout", Expires: exp, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	}
	log.Printf("login %s", claims.Email)
	http.Redirect(w, r, parts[2], http.StatusSeeOther)
}

func (a *auth) logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	http.SetCookie(w, &http.Cookie{Name: stateCookie, Path: "/auth/", MaxAge: -1, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	http.SetCookie(w, &http.Cookie{Name: logoutHintCookie, Path: "/auth/logout", MaxAge: -1, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	if a.endSessionURL == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if hint, err := r.Cookie(logoutHintCookie); err == nil && hint.Value != "" {
		a.finishLogout(w, r, hint.Value)
		return
	}
	if a.user(r) == "" {
		destination := "/"
		if r.PostFormValue("provider") == "1" {
			destination = a.endSessionURL
		}
		http.Redirect(w, r, destination, http.StatusSeeOther)
		return
	}
	a.authorize(w, r, "logout", "none")
}

func (a *auth) finishLogout(w http.ResponseWriter, r *http.Request, hint string) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	returnURL := strings.TrimSuffix(a.oauth.RedirectURL, "/auth/callback") + "/"
	render(w, r, pages.ProviderLogout(a.endSessionURL, returnURL, hint))
}
