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
	token, err := auth.MakeJWT(user.ID, cfg.secret, time.Duration(3600) * time.Second)
	if err != nil {
		log.Printf("Error generating JWT: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Generate and store a refresh token
	param := database.CreateRefreshTokenParams{
		Token: auth.MakeRefreshToken(),
		UserID: user.ID,
	}
	newRefToken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), param)
	if err != nil {
		log.Printf("Error creating token in db: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Reply with user info if logged in
	respWithJson(w, http.StatusOK, User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		Token: token,
		Refresh:newRefToken.Token,
	})
}

func (cfg *apiConfig) refreshHandler(w http.ResponseWriter, r *http.Request) {
	type tokenResp struct {
		Token string `json:"token"`
	}

	// Parse the token from the request header
	reqToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting Auth header: %s", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Get the token from the database
	dbToken, err := cfg.dbQueries.GetRefreshToken(r.Context(), reqToken)
	if err != nil || dbToken.RevokedAt.Valid {
		log.Printf("Requested token is revoked")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	
	// Get user by token, generate and new accesstoken
	user, _ := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), dbToken.Token)
	newToken, err := auth.MakeJWT(user.ID, cfg.secret, time.Duration(3600) * time.Second)
	if err != nil {
		log.Printf("%s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	
	// Respond with the new access token for the user
	respWithJson(w, http.StatusOK, tokenResp{
		Token: newToken,
	})
}


func (cfg *apiConfig) revokeRefHandler(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("%s", err)
		w.WriteHeader(http.StatusBadRequest)
	}
	cfg.dbQueries.RevokeRefreshToken(r.Context(), token)
	if err != nil {
		log.Printf("%s", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusNoContent)

}


func (cfg *apiConfig) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	// Get access token from the header
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("%s", err)
		w.WriteHeader(http.StatusUnauthorized)
	}
	// Validate token, return the user ID
	userID, err := auth.ValidateJWT(accessToken, cfg.secret)
	if err != nil {
		log.Printf("Error validating token %s", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	// Decode the request body into a userUpdate struct
	type userUpdate struct {
		Password string `json:"password"`
		Email string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	update := userUpdate{}
	err = decoder.Decode(&update)
	if err != nil {
		log.Printf("Error decoding parameters: %s" , err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Hash the new password
	hashedPword, err := auth.HashPassword(update.Password)
	if err != nil {
		log.Printf("Error getting pword hash %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Update the Email and Password and return the User
	updateParam := database.UpdateUserEmailPasswordParams{
		HashedPassword: hashedPword,
		Email: update.Email,
		ID: userID,
	}
	user, err := cfg.dbQueries.UpdateUserEmailPassword(r.Context(), updateParam)
	if err != nil {
		log.Printf("Error updating user properties: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Return User as json in the response
	respWithJson(w, http.StatusOK, User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
	})
}
