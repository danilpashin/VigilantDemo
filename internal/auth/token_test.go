package auth

import (
	"strings"
	"testing"
)

func TestTokenUsesJWTKeyEnvironmentVariable(t *testing.T) {
	t.Setenv("JWT_KEY", "")
	if _, err := GenerateToken(1); err == nil {
		t.Fatal("expected GenerateToken to reject an empty JWT_KEY")
	}
	if err := ValidateSigningKey(); err == nil {
		t.Fatal("expected ValidateSigningKey to reject an empty JWT_KEY")
	}

	key := strings.Repeat("k", minimumSigningKeyLength)
	t.Setenv("JWT_KEY", key)

	token, err := GenerateToken(42)
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}
	userID, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}
	if userID != 42 {
		t.Fatalf("ValidateToken returned user ID %d; want 42", userID)
	}
}
