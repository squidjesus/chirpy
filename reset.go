package main

import (
	"net/http"
	"log"
	"fmt"
)

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, req *http.Request) {
	if cfg.platform != "dev" {
		log.Printf("Un-authorized endpoint")
		w.WriteHeader(http.StatusForbidden)
		return
	}
	cfg.fileserverHits.Swap(0)
	del, err := cfg.dbQueries.DeleteUsers(req.Context())
	if err != nil {
		log.Printf("Error marshalling json: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	replyText := fmt.Sprintf(" * Users cleared: %d\n * Hits counter reset", del)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(replyText))
}
