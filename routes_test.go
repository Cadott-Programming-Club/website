package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"website/pages"
)

func TestLessonLabel(t *testing.T) {
	numbered := pages.Lesson{Number: 4, Slug: "04-enemy-brains", When: "Fall", Title: "Enemy Brains"}
	if got := numbered.Label(); got != "Lesson 4" {
		t.Fatalf("numbered.Label() = %q, want %q", got, "Lesson 4")
	}

	bonus := pages.Lesson{Bonus: true, Slug: "bonus-ai-usage-limits", When: "Fall", Title: "Own Your AI Usage"}
	if got := bonus.Label(); got != "Bonus" {
		t.Fatalf("bonus.Label() = %q, want %q", got, "Bonus")
	}
}

func TestBonusLessonRoutes(t *testing.T) {
	mux := http.NewServeMux()
	routes(mux, t.TempDir())

	t.Run("lessons index lists bonus lesson with Bonus label", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/2026-27/", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /2026-27/ status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `/2026-27/bonus-ai-usage-limits/`) {
			t.Fatalf("lessons index missing bonus lesson URL")
		}
		if !strings.Contains(body, `/2026-27/bonus-worktrees-parallel-chats/`) {
			t.Fatalf("lessons index missing worktrees bonus lesson URL")
		}
		if !strings.Contains(body, "Bonus") {
			t.Fatalf("lessons index missing Bonus badge")
		}
	})

	t.Run("bonus lesson page renders frame", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/2026-27/bonus-ai-usage-limits/", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /2026-27/bonus-ai-usage-limits/ status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `/2026-27/bonus-ai-usage-limits/slides.html?embed=1`) {
			t.Fatalf("bonus lesson page missing embedded slides URL")
		}
	})

	t.Run("bonus slide HTML serves embedded deck when embedded", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/2026-27/bonus-ai-usage-limits/slides.html?embed=1", nil)
		req.Header.Set("Sec-Fetch-Dest", "iframe")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET embedded bonus slides status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("Content-Type = %q, want text/html", ct)
		}
		if !strings.Contains(rec.Body.String(), "Own Your AI Usage") {
			t.Fatalf("embedded bonus slide missing expected title")
		}
	})

	t.Run("worktrees bonus slide HTML serves embedded deck when embedded", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/2026-27/bonus-worktrees-parallel-chats/slides.html?embed=1", nil)
		req.Header.Set("Sec-Fetch-Dest", "iframe")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET embedded worktrees bonus slides status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("Content-Type = %q, want text/html", ct)
		}
		if !strings.Contains(rec.Body.String(), "Worktrees") {
			t.Fatalf("embedded worktrees bonus slide missing expected title")
		}
	})

	t.Run("direct slide URL without embed redirects to lesson frame", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/2026-27/bonus-ai-usage-limits/slides.html", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("GET direct slides status = %d, want 302", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/2026-27/bonus-ai-usage-limits/" {
			t.Fatalf("Location = %q, want /2026-27/bonus-ai-usage-limits/", loc)
		}
	})
}
