package app

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-med/backend/internal/config"
)

func TestHTTPSRedirect(t *testing.T) {
	tests := []struct {
		name       string
		proto      string
		host       string
		uri        string
		tls        bool
		require    bool
		wantStatus int
		wantLoc    string
		wantHSTS   bool
	}{
		{"plain http redirects", "", "example.com", "/api/summary?x=1", false, true, http.StatusPermanentRedirect, "https://example.com/api/summary?x=1", false},
		{"forwarded https passes", "https", "example.com", "/api/summary", false, true, http.StatusOK, "", true},
		{"forwarded list passes", "https, http", "example.com", "/api/summary", false, true, http.StatusOK, "", true},
		{"tls passes", "", "example.com", "/api/summary", true, true, http.StatusOK, "", true},
		{"healthz exempt", "", "example.com", "/api/healthz", false, true, http.StatusOK, "", false},
		{"disabled passes http", "", "example.com", "/api/summary", false, false, http.StatusOK, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := &App{cfg: &config.Config{RequireHTTPS: tc.require}}
			h := a.httpsRedirect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+tc.uri, nil)
			req.Host = tc.host
			if tc.proto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.proto)
			}
			if tc.tls {
				req.TLS = &tls.ConnectionState{}
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if got := rec.Header().Get("Location"); got != tc.wantLoc {
				t.Errorf("Location = %q, want %q", got, tc.wantLoc)
			}
			if got := rec.Header().Get("Strict-Transport-Security") != ""; got != tc.wantHSTS {
				t.Errorf("HSTS present = %v, want %v", got, tc.wantHSTS)
			}
		})
	}
}

func TestSecureCookieWithHTTPS(t *testing.T) {
	a := New(&config.Config{RequireHTTPS: true}, nil, nil, nil)
	if !a.sessions.Options.Secure {
		t.Fatal("session cookie must be Secure when REQUIRE_HTTPS=true")
	}
	b := New(&config.Config{RequireHTTPS: false}, nil, nil, nil)
	if b.sessions.Options.Secure {
		t.Fatal("session cookie must not be Secure in local http mode")
	}
}
