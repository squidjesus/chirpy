package main

import (
	"net/http"
	"time"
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


func (cfg *apiConfig) userLoginHandler(w http.ResponseWriter, r *http.Request) {

	// Decode request
	type loginParams struct {
		Password string `json:"password"`
		Email string `json:"email"`
		Expires int `json:"expires_in_seconds"`
	}
	// Decode the request Body
	decoder := json.NewDecoder(r.Body)
	reqInput := loginParams{}
	err := decoder.Decode(&reqInput)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Set the Expiration
	if reqInput.Expires == 0 || reqInput.Expires > 3600 {
		reqInput.Expires = 3600
	}
	// Get User
	user, err := cfg.dbQueries.GetUserByEmail(r.Context(), reqInput.Email)
	if err != nil {
		log.Printf("Error getting user %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Check password hash
	match, err := auth.CheckPasswordHash(reqInput.Password, user.HashedPassword)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Log attempt and return 401 if no match
	if !match {
		log.Printf("Failed login attempt for %s", user.Email)
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Incorrect email or password"))
		return
	}
	// Generate a JWT if success
	token, err := auth.MakeJWT(user.ID, cfg.secret, time.Duration(reqInput.Expires) * time.Second)

	// Reply with user info if logged in
	respWithJson(w, http.StatusOK, User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		Token: token,
	})
}
