package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAttendanceAccess(t *testing.T) {
	for _, tc := range []struct {
		name, email string
		status      int
	}{
		{"visitor", "", http.StatusSeeOther},
		{"club member", "member@example.test", http.StatusForbidden},
		{"advisor", "advisor@example.test", http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &auth{devUser: tc.email, allowed: []string{"advisor@example.test"}}
			called := false
			handler := a.withAccount(a.require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			})))
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/admin/meetings", nil))
			if w.Code != tc.status || called != (tc.status == http.StatusNoContent) {
				t.Fatalf("status %d, attendance handler called %v", w.Code, called)
			}
			if tc.status == http.StatusForbidden {
				for _, want := range []string{tc.email, "Choose another account", "/auth/logout"} {
					if !strings.Contains(w.Body.String(), want) {
						t.Errorf("access page missing %q", want)
					}
				}
			}
		})
	}
}

func TestLogoutReturnsToClub(t *testing.T) {
	a := &auth{secure: true, endSessionURL: "https://identity.example.test/end-session"}
	a.oauth.RedirectURL = "https://club.example.test/auth/callback"
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	r.AddCookie(&http.Cookie{Name: logoutHintCookie, Value: "example-hint"})
	w := httptest.NewRecorder()
	a.logout(w, r)
	for _, want := range []string{a.endSessionURL, "https://club.example.test/", "example-hint"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("sign-out form missing %q", want)
		}
	}
	paths := map[string]string{sessionCookie: "/", stateCookie: "/auth/", logoutHintCookie: "/auth/logout"}
	for _, c := range w.Result().Cookies() {
		if c.Path != paths[c.Name] || c.MaxAge >= 0 {
			t.Errorf("cookie %q was not cleared on its original path", c.Name)
		}
		delete(paths, c.Name)
	}
	if len(paths) != 0 {
		t.Fatalf("cookies missing from logout response: %v", paths)
	}
}

func TestAttendanceSignInRetainsSession(t *testing.T) {
	const path = "/admin/meetings/new?date=2026-12-01&session=resource"
	r := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	a := &auth{}
	a.require(http.NotFoundHandler()).ServeHTTP(w, r)
	location, err := w.Result().Location()
	if err != nil {
		t.Fatal(err)
	}
	if location.Path != "/auth/login" || location.Query().Get("next") != path {
		t.Fatalf("unexpected sign-in redirect %q", location)
	}
}

func TestExpiredCallbackOffersRecovery(t *testing.T) {
	w := httptest.NewRecorder()
	a := &auth{}
	a.callback(w, httptest.NewRequest(http.MethodGet, "/auth/callback", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expired callback status = %d", w.Code)
	}
	for _, want := range []string{"Choose another account", "Log out", "/auth/logout"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("callback recovery page missing %q", want)
		}
	}
}
