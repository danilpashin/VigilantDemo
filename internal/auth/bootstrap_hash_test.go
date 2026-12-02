package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBootstrapAdminPasswordHash(t *testing.T) {
	const bootstrapHash = "$2a$12$rKxbR7kje0YgsWHC/DaZie3Rv1Ozbrnm.OsNY5DNppBRAcmIfCePS"
	if err := bcrypt.CompareHashAndPassword([]byte(bootstrapHash), []byte("ChangeMe-At-First-Password-2026!")); err != nil {
		t.Fatalf("bootstrap migration hash does not match documented temporary password: %v", err)
	}
}
