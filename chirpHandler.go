package main

import (
	"net/http"
	"log"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/squidjesus/chirpy/internal/database"
	"github.com/squidjesus/chirpy/internal/auth"
)


func (cfg *apiConfig) postChirpHandler(w http.ResponseWriter, r *http.Request) {
	// Decode
	decoder := json.NewDecoder(r.Body)
	params := Chirp{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	
	// Get and Validate the users token
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Invalid or missing token in request: %s", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		log.Printf("Error validating token %s", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Validate and post the Chirp
	if len(params.Body) > 140 {
		respWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	cleanText := checkProfane(params.Body)
	// Post chirp to db
	chirpParams := database.CreateChirpParams{
		Body: cleanText,
		UserID: userID,
	}
	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), chirpParams)
	if err != nil {
		log.Printf("Error posting chirp %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	respWithJson(w, http.StatusCreated, Chirp{
		ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body: chirp.Body,
		UserID: chirp.UserID,
	})

}


func (cfg *apiConfig) getAllChirpHandler(w http.ResponseWriter, r *http.Request) {
	// Get Users
	dat, err := cfg.dbQueries.GetChirps(r.Context())
	if err != nil {
		log.Printf("Error getting chirps: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	chirpArray := ChirpArray{}
	for _, chirp := range dat {
		chirpArray.Chirps = append(chirpArray.Chirps, Chirp{
			ID: chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body: chirp.Body,
			UserID: chirp.UserID,
		})
	}
	respWithJson(w, http.StatusOK, chirpArray.Chirps)
}


func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
	// Get the ID from the req
	chirpId, err := uuid.Parse(r.PathValue("ChirpID"))
	if err != nil {
		log.Printf("Error parsing ChirpID: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Get the chirp
	chirp, err := cfg.dbQueries.GetChirp(r.Context(), chirpId) 
	if err != nil {
		log.Printf("Error getting chirp %s" , err)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	respWithJson(w, http.StatusOK, Chirp{
		ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body: chirp.Body,
		UserID: chirp.UserID,
	})
}
