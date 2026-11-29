package main

import (
	"net/http"
	"log"
	"encoding/json"
)

func (cfg *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	type userParams struct {
		Email string `json:"email"`
	}
	//decode
	decoder := json.NewDecoder(r.Body)
	params := userParams{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Create the user
	user, err := cfg.dbQueries.CreateUser(r.Context(), params.Email)
	if err != nil {
		log.Printf("Error creating new user: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Send the reply back
	respWithJson(w, http.StatusCreated, User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
	})
	
}
