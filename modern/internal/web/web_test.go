package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "نجم راديوس") || !strings.Contains(w.Body.String(), `dir="rtl"`) {
		t.Fatalf("invalid preview: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "ليست جاهزة للاستخدام الفعلي") {
		t.Fatal("missing development warning")
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("missing security headers")
	}
}

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK || w.Body.String() != "{\"status\":\"ok\",\"mode\":\"development\"}\n" {
		t.Fatalf("unexpected health: %d %s", w.Code, w.Body.String())
	}
}

func TestUnimplementedRoutesFailClosed(t *testing.T) {
	for _, tc := range []struct{ method, path string; status int }{
		{"POST", "/", 405},
		{"POST", "/healthz", 405},
		{"GET", "/api/users", 404},
		{"POST", "/api/router/reboot", 404},
		{"GET", "/admin.php", 404},
	} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
}
