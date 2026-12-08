package auth

import (
	"testing"
	"github.com/google/uuid"
	"time"
	"net/http"
)

func TestCheckMakeJWT(t *testing.T) {
	userId := uuid.New()
	tests := []struct {
		name string
		userId uuid.UUID
		inSecret string
		checkSecret string
		expires time.Duration
		want uuid.UUID
	}{
		{"Matching secret", userId, "all your base", "all your base", 2*time.Hour, userId},
		{"Wrong secret", userId, "all your base", "some your base", 2*time.Hour, uuid.Nil},
		{"Short expire", userId, "all your base", "all your base", 2*time.Millisecond, uuid.Nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := MakeJWT(tt.userId, tt.inSecret, tt.expires)
			if err != nil {
				t.Errorf("Error making token: %s", err)
			}
			if got, _ := ValidateJWT(token, tt.checkSecret); got != tt.want {
				t.Errorf("Want: %v, Got %v", tt.want, got)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name string
		key string
		value string
		want string
	}{
		{"Valid Auth Header", "Authorization", "Bearer all_your_base", "all_your_base"},
		{"No Auth Header", "Fleebs", "Bearer all_your_base", ""},
	}
	for _, tt := range tests {
		req, err := http.NewRequest("GET", "https://api.com", nil)
		if err != nil {
			t.Errorf("Error creating req")
		}
		req.Header.Set(tt.key, tt.value)
		t.Run(tt.name, func(t *testing.T) {
			got, _ := GetBearerToken(req.Header)
			if got != tt.want {
				t.Errorf("Want: %s, Got %s", tt.want, got)
			}
		})
	}
}
