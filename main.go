package main

import (
	"log"
	"net/http"
	"fmt"
	"sync/atomic"
)


func main() {
	cfg := apiConfig{}

	mux := http.NewServeMux()
	
	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", readyHandler)

	mux.HandleFunc("GET /admin/metrics", cfg.metricsHandler)

	mux.HandleFunc("POST /admin/reset", cfg.resetHandler)

	mux.HandleFunc("POST /api/validate_chirp", validateChirpHandler)

	s := http.Server{
		Addr: ":8080",
		Handler: mux,
	}

	fmt.Println("Starting server on port: " + s.Addr)
	log.Fatal(s.ListenAndServe())
}

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
