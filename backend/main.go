package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/dmitrytronin/social-sandbox-backend-test/backend/docs"
)

const serviceName = "social-sandbox-backend-test"

func main() {
	server := &http.Server{
		Addr:              "0.0.0.0:8081",
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Starting %s on %s", serviceName, server.Addr)
	log.Fatal(server.ListenAndServe())
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	docs.Register(mux)
	mux.HandleFunc("/", serveAPI)
	return withCORS(mux)
}

type apiResponse struct {
	Service string `json:"service"`
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
}

func serveAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	response := apiResponse{Service: serviceName}
	switch path {
	case "/api/health":
		response.Status = "ok"
	case "/api/message":
		response.Message = "Hello from the Social Sandbox backend test service."
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not Found"})
		return
	}
	if path != r.URL.Path {
		target := *r.URL
		target.Path = path
		w.Header().Set("Location", target.RequestURI())
		w.WriteHeader(http.StatusTemporaryRedirect)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"detail": "Method Not Allowed"})
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

// Permit cross-origin requests so the browser test can diagnose a wrong backend host.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			if method := r.Header.Get("Access-Control-Request-Method"); r.Method == http.MethodOptions && method != "" {
				preflight(w, r, method)
				return
			}
			if r.Header.Get("Cookie") != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
			}
		}
		next.ServeHTTP(w, r)
	})
}

func preflight(w http.ResponseWriter, r *http.Request, method string) {
	methods := []string{"DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"}
	h := w.Header()
	h.Set("Access-Control-Allow-Methods", strings.Join(methods, ", "))
	h.Set("Access-Control-Max-Age", "600")
	if headers := r.Header.Get("Access-Control-Request-Headers"); headers != "" {
		h.Set("Access-Control-Allow-Headers", headers)
	}
	h.Set("Content-Type", "text/plain; charset=utf-8")
	if !slices.Contains(methods, method) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Disallowed CORS method"))
		return
	}
	w.Write([]byte("OK"))
}
