package main

import (
	"testing"
)

func TestCheckProfane(t *testing.T) {
	tests := []struct {
		name string
		in string
		want string
	}{
		{"One bad word", "kerfuffle", "****"},
		{"Mixed caps", "KerFuFflE", "****"},
		{"With !", "kerfuffle!", "kerfuffle!"},
		{"Others", "We have a Kerfuffle sharbert fornax", "We have a **** **** ****"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkProfane(tt.in); got != tt.want {
				t.Errorf("Checked: %s; want: %s, got: %s", tt.in, tt.want, got)
			}
		})
	}
}
