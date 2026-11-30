package main

import (
	"github.com/google/uuid"
	"time"
)


type User struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	PasswordHash string `json:"password_hash"`
	Email string `json:"email"`
}
