package main

import (
	"encoding/json"
	"net/http"
	"log"
	"strings"
)

func validateChirpHandler(w http.ResponseWriter, r *http.Request){
	type reqParams struct {
		Body string `json:"body"`
	}
	type responseParams struct {
		Cleaned string `json:"cleaned_body"`
	}

	// Decode request
	decoder := json.NewDecoder(r.Body)
	params := reqParams{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(500)
		return
	}

	// Validation checks
	if len(params.Body) > 140 {
		respWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	cleanText := checkProfane(params.Body)
	respWithJson(w, http.StatusOK, responseParams{
		Cleaned: cleanText,
	})
}


func checkProfane(text string) string {
	clean := []string{}
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert": {},
		"fornax": {},
	}
	for _, word := range strings.Split(text, " ") { 
		if _, ok := badWords[strings.ToLower(word)]; ok {
			clean = append(clean, "****")
		} else {
			clean = append(clean, word)
		}
	}	
	return strings.Join(clean, " ")
}
