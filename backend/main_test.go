package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	handler := newHandler()
	for _, tc := range []struct {
		method string
		path   string
		status int
		body   map[string]string
	}{
		{"GET", "/api/health", http.StatusOK, map[string]string{
			"service": "social-sandbox-backend-test",
			"status":  "ok",
		}},
		{"GET", "/api/message", http.StatusOK, map[string]string{
			"service": "social-sandbox-backend-test",
			"message": "Hello from the Social Sandbox backend test service.",
		}},
		{"GET", "/api/missing", http.StatusNotFound, map[string]string{"detail": "Not Found"}},
		{"POST", "/api/message", http.StatusMethodNotAllowed, map[string]string{"detail": "Method Not Allowed"}},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Origin", "http://localhost:5173")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
				t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(body, tc.body) {
				t.Errorf("body = %v, want %v", body, tc.body)
			}
		})
	}
}

func TestCORSPreflight(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/message", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "x-example")
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "GET") {
		t.Errorf("Access-Control-Allow-Methods = %q, want GET included", got)
	}
	for name, want := range map[string]string{
		"Access-Control-Allow-Origin":      "*",
		"Access-Control-Allow-Headers":     "x-example",
		"Access-Control-Allow-Credentials": "",
	} {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestTrailingSlash(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/message/?test=1", nil)
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != "/api/message?test=1" {
		t.Errorf("redirect = %d %q, want 307 /api/message?test=1", rec.Code, rec.Header().Get("Location"))
	}
}

func TestDocumentation(t *testing.T) {
	handler := newHandler()
	for _, path := range []string{"/docs", "/redoc"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/openapi.json") {
			t.Errorf("%s should serve the API documentation using /openapi.json", path)
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/health", "/api/message"} {
		if spec.Paths[path]["get"] == nil {
			t.Errorf("GET %s missing from OpenAPI schema", path)
		}
	}
}
