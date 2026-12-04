package auth

import (
	"testing"
	"github.com/google/uuid"
	"time"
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

