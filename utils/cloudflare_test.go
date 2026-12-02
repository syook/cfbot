package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withFakeCloudflare(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	original := cloudflareAPIBaseURL
	cloudflareAPIBaseURL = server.URL
	t.Cleanup(func() {
		cloudflareAPIBaseURL = original
		server.Close()
	})
}

func TestCreateOriginCACertificateUsesBearerToken(t *testing.T) {
	withFakeCloudflare(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/certificates" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization header = %q", got)
		}
		if got := r.Header.Get("X-Auth-User-Service-Key"); got != "" {
			t.Errorf("legacy service key header should not be sent, got %q", got)
		}
		var body originCACertificateRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.RequestType != "origin-rsa" || body.RequestedValidity != 7 || body.CSR != "csr" || len(body.Hostnames) != 2 {
			t.Errorf("unexpected body %+v", body)
		}
		w.Write([]byte(`{"success":true,"errors":[],"result":{"id":"cert-1","certificate":"PEM"}}`))
	})

	certificate, err := createOriginCACertificate("test-token", originCACertificateRequest{
		Hostnames: []string{"example.com", "*.example.com"}, RequestType: "origin-rsa", RequestedValidity: 7, CSR: "csr",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if certificate.ID != "cert-1" || certificate.Certificate != "PEM" {
		t.Errorf("unexpected certificate %+v", certificate)
	}
}

func TestCreateOriginCACertificateSurfacesAPIErrors(t *testing.T) {
	withFakeCloudflare(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"success":false,"errors":[{"code":10000,"message":"Authentication error"}],"result":null}`))
	})

	_, err := createOriginCACertificate("bad-token", originCACertificateRequest{})
	if err == nil || !strings.Contains(err.Error(), "10000: Authentication error") || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("expected authentication error, got %v", err)
	}
}

func TestCreateOriginCACertificateHandlesNonJSON(t *testing.T) {
	withFakeCloudflare(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`<html>bad gateway</html>`))
	})

	_, err := createOriginCACertificate("token", originCACertificateRequest{})
	if err == nil || !strings.Contains(err.Error(), "HTTP 502") {
		t.Fatalf("expected HTTP 502 error, got %v", err)
	}
}

func TestRevokeOriginCACertificate(t *testing.T) {
	withFakeCloudflare(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/certificates/cert-1" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization header = %q", got)
		}
		w.Write([]byte(`{"success":true,"errors":[],"result":{"id":"cert-1"}}`))
	})

	if err := revokeOriginCACertificate("test-token", "cert-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
