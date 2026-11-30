package auth

import (
	"testing"
)

func TestCheckProfane(t *testing.T) {
	tests := []struct {
		name string
		password string
		want bool
	}{
		{"Pw Correct", "password", true},
		{"Pw Incorrect", "passwo1rd", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword("password")
			if err != nil {
				t.Errorf("Error hashing password: %s", err)
			}
			if got, _ := CheckPasswordHash(tt.password, hash); got != tt.want {
				t.Errorf("Want: %t, Got %t", tt.want, got)
			}
		})
	}
}
