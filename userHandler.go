package main

import (
	"net/http"
	"log"
	"encoding/json"
	"github.com/squidjesus/chirpy/internal/database"
	"github.com/squidjesus/chirpy/internal/auth"
)

func (cfg *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	type userParams struct {
		Password string `json:"password"`
		Email string `json:"email"`
	}
	//decode
	decoder := json.NewDecoder(r.Body)
	user := userParams{}
	err := decoder.Decode(&user)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Hash the password
	hashedPword, err := auth.HashPassword(user.Password)
	if err != nil {
		log.Printf("Error getting pword hash %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Create the user
	params := database.CreateUserParams{
		HashedPassword: hashedPword,
		Email: user.Email,
	}
	newUser, err := cfg.dbQueries.CreateUser(r.Context(), params)
	if err != nil {
		log.Printf("Error creating new user: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Send the reply back
	respWithJson(w, http.StatusCreated, User{
		ID: newUser.ID,
		CreatedAt: newUser.CreatedAt,
		UpdatedAt: newUser.UpdatedAt,
		Email: newUser.Email,
	})
}


func (cfg *apiConfig) loginUserHandler(w http.ResponseWriter, r *http.Request) {
	type loginParams struct {
		Password string `json:"password"`
		Email string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	user := loginParams{}
	err := decoder.Decode(&user)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Check password hash
	match, err := auth.CheckPasswordHash(user.Password)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	

}
