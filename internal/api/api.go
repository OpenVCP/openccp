// Package api defines the frozen v0 contract boundary of openccp-manager.
package api

import (
	"encoding/json"
	"net/http"
)

// New returns the contract mux. Every tenant endpoint answers 501 with an
// explicit NOT_IMPLEMENTED detail until the v0.1.0 implementation lands;
// only the health probes are live. Nothing here fabricates tenants,
// clusters or capacity.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ready\n"))
	})
	for _, pattern := range []string{
		"POST /api/v1/auth/login",
		"GET /api/v1/ccp/status",
		"GET /api/v1/clusters",
		"POST /api/v1/clusters",
		"GET /api/v1/clusters/{id}",
		"GET /api/v1/clusters/{id}/capacity",
		"GET /api/v1/orgs",
		"POST /api/v1/orgs",
		"GET /api/v1/orgs/{id}",
		"GET /api/v1/pvdcs",
		"POST /api/v1/pvdcs",
		"GET /api/v1/pvdcs/{id}",
		"GET /api/v1/vdcs",
		"POST /api/v1/vdcs",
		"GET /api/v1/vdcs/{id}",
		"GET /api/v1/tasks",
		"GET /api/v1/events",
		"GET /api/v1/audit",
	} {
		mux.HandleFunc(pattern, notImplemented)
	}
	return mux
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"detail": "NOT_IMPLEMENTED",
		"route":  r.Pattern,
	})
}
