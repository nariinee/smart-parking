package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	handler := buildHandler(
		"http://localhost:8081",
		"http://localhost:8082",
		t.TempDir(),
	)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("got Content-Type %q, want application/json", contentType)
	}

	if !strings.Contains(rec.Body.String(), `"service":"api-gateway"`) {
		t.Errorf("unexpected response body: %s", rec.Body.String())
	}
}

func TestSessionProxy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "session-service: %s %s", r.Method, r.URL.Path)
	}))
	defer backend.Close()

	handler := buildHandler(backend.URL, "http://localhost:8082", t.TempDir())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	if !strings.Contains(rec.Body.String(), "session-service") {
		t.Errorf("request was not forwarded to session-service: %s", rec.Body.String())
	}

	if !strings.Contains(rec.Body.String(), "POST /api/v1/sessions") {
		t.Errorf("unexpected backend response: %s", rec.Body.String())
	}
}

func TestBillingProxy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "billing-service: %s %s", r.Method, r.URL.Path)
	}))
	defer backend.Close()

	handler := buildHandler("http://localhost:8081", backend.URL, t.TempDir())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/pay", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	if !strings.Contains(rec.Body.String(), "billing-service") {
		t.Errorf("request was not forwarded to billing-service: %s", rec.Body.String())
	}

	if !strings.Contains(rec.Body.String(), "POST /api/v1/invoices/pay") {
		t.Errorf("unexpected backend response: %s", rec.Body.String())
	}
}

func TestProxyBackendUnavailable(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	target := backend.URL
	backend.Close()

	handler := buildHandler(target, "http://localhost:8082", t.TempDir())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadGateway)
	}
}

func TestSwaggerYAML(t *testing.T) {
	docsDir := t.TempDir()

	content := "openapi: 3.0.3"
	if err := os.WriteFile(filepath.Join(docsDir, "swagger.yaml"), []byte(content), 0600); err != nil {
		t.Fatalf("failed to create swagger file: %v", err)
	}

	handler := buildHandler("http://localhost:8081", "http://localhost:8082", docsDir)

	req := httptest.NewRequest(http.MethodGet, "/swagger.yaml", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	if strings.TrimSpace(rec.Body.String()) != content {
		t.Errorf("got body %q, want %q", rec.Body.String(), content)
	}
}

func TestSwaggerUIFile(t *testing.T) {
	docsDir := t.TempDir()
	swaggerDir := filepath.Join(docsDir, "swagger-ui")

	if err := os.MkdirAll(swaggerDir, 0700); err != nil {
		t.Fatalf("failed to create Swagger UI directory: %v", err)
	}

	content := "<html>Swagger UI test</html>"
	if err := os.WriteFile(filepath.Join(swaggerDir, "index.html"), []byte(content), 0600); err != nil {
		t.Fatalf("failed to create Swagger UI file: %v", err)
	}

	handler := buildHandler("http://localhost:8081", "http://localhost:8082", docsDir)

	req := httptest.NewRequest(http.MethodGet, "/swagger/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	if !strings.Contains(rec.Body.String(), "Swagger UI test") {
		t.Errorf("unexpected response body: %s", rec.Body.String())
	}
}
