// Package docs serves the API description and its browser views.
package docs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.json
var openAPI []byte

//go:embed swagger.html
var swagger []byte

//go:embed redoc.html
var redoc []byte

// Register adds documentation routes to mux.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /openapi.json", document("application/json", openAPI))
	mux.HandleFunc("GET /docs", document("text/html; charset=utf-8", swagger))
	mux.HandleFunc("GET /redoc", document("text/html; charset=utf-8", redoc))
}

func document(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Write(body)
	}
}
