package handler

import (
	"io/fs"
	"net/http"

	"github.com/RealGrinch/go-orders-api/api"
)

func OpenAPISpec(w http.ResponseWriter, _ *http.Request) {
	data, err := api.FS.ReadFile("openapi.yaml")
	if err != nil {
		http.Error(w, "openapi spec unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(data)
}

func SwaggerUI(w http.ResponseWriter, _ *http.Request) {
	data, err := fs.ReadFile(api.FS, "docs/index.html")
	if err != nil {
		http.Error(w, "swagger ui unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func Root(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(`{"service":"go-orders-api","demo":true,"docs":"/docs","openapi":"/openapi.yaml","health":"/healthz"}`))
}
