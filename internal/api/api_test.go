package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthProbes(t *testing.T) {
	handler := New()
	for path, want := range map[string]string{"/health/live": "ok", "/health/ready": "ready"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
}

func TestContractRoutesAreExplicit(t *testing.T) {
	handler := New()
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/auth/login"},
		{http.MethodGet, "/api/v1/ccp/status"},
		{http.MethodGet, "/api/v1/clusters"},
		{http.MethodPost, "/api/v1/clusters"},
		{http.MethodGet, "/api/v1/clusters/openvcp-01"},
		{http.MethodGet, "/api/v1/clusters/openvcp-01/capacity"},
		{http.MethodGet, "/api/v1/orgs"},
		{http.MethodPost, "/api/v1/orgs"},
		{http.MethodGet, "/api/v1/orgs/cliente01"},
		{http.MethodGet, "/api/v1/pvdcs"},
		{http.MethodPost, "/api/v1/pvdcs"},
		{http.MethodGet, "/api/v1/pvdcs/production"},
		{http.MethodGet, "/api/v1/vdcs"},
		{http.MethodPost, "/api/v1/vdcs"},
		{http.MethodGet, "/api/v1/vdcs/cliente01-prod"},
		{http.MethodGet, "/api/v1/tasks"},
		{http.MethodGet, "/api/v1/events"},
		{http.MethodGet, "/api/v1/audit"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		body := w.Body.String()
		if w.Code != http.StatusNotImplemented || !strings.Contains(body, `"detail":"NOT_IMPLEMENTED"`) || !strings.Contains(body, `"route":`) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(tc, w.Code, body)
		}
	}
}

func TestUnknownRoutesStayHonest(t *testing.T) {
	handler := New()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil))
	if w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatal(w.Code)
	}
}
