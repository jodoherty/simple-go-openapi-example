package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"simple-api/internal/api"
	"simple-api/internal/docs"

	"go.yaml.in/yaml/v4"
)

//go:embed openapi.yml
var specFileBytes []byte

// NewHandlerForOpenAPI returns an openapi.json HTTP Handler.
// It utilizes the embedded openapi.yml specification, encodes it into JSON
// ahead of time, and serves that in-memory JSON representation in the returned
// HTTP handler.
func NewHandlerForOpenAPI() (http.Handler, error) {
	var v any
	err := yaml.Unmarshal(specFileBytes, &v)
	if err != nil {
		return nil, fmt.Errorf("openapi.yml spec file parsing error: %w", err)
	}
	jsonSpecBytes, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("openapi.json spec encoding error: %w", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(jsonSpecBytes)
	}), nil
}

func main() {
	server := api.NewServer()

	specHandler, err := NewHandlerForOpenAPI()
	if err != nil {
		log.Fatal(err)
	}

	docsHandler, err := docs.NewHandler()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /openapi.json", specHandler)
	mux.Handle("/docs/", http.StripPrefix("/docs/", docsHandler))

	h := api.HandlerFromMux(server, mux)

	s := &http.Server{
		Handler: h,
		Addr:    ":8000",
	}

	log.Print("Starting server on port 8000")

	log.Fatal(s.ListenAndServe())
}
