package auth

import (
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"net/http"
	"strings"
	"errors"
)

func MakeJWT(UserID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer: "chirpy-access",
		IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject: UserID.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		log.Printf("Error signing token %s", err)
		return "", err
	}
	return signedToken, nil
}


func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {

	parsed, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	}) 
	if err != nil {
		log.Printf("ValidateJWT error: %s", err)
		return uuid.UUID{}, err
	}
	subject, err := parsed.Claims.GetSubject()	
	if err != nil {
		log.Printf("ValidateJWT error: %s", err)
		return uuid.UUID{}, err
	}
	userId, err := uuid.Parse(subject)
	if err != nil {
		log.Printf("ValidateJWT error: %s", err)
		return uuid.UUID{}, err
	}
	return userId, nil
}


func GetBearerToken(headers http.Header) (string, error) {
	authToken := headers.Get("Authorization")
	if authToken == "" {
		return "", errors.New("Auth header not provided")
	}
	return strings.TrimSpace(strings.Fields(authToken)[1]), nil
}
