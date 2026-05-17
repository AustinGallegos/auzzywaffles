package auth_test

import (
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
)

func TestHashToken(t *testing.T) {
	const token = "testtoken"
	const expected = "ada63e98fe50eccb55036d88eda4b2c3709f53c2b65bc0335797067e9a2a5d8b"

	got := auth.HashToken(token)
	if got != expected {
		t.Errorf("HashToken(%q) = %s, want %s", token, got, expected)
	}
}
