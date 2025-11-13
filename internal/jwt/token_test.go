package jwt

import (
	"testing"
)

// Make sure to run: go test ./internal/jwt -v

func TestGenerateAndVerifyToken(t *testing.T) {
	// Load your keys first — or fail early
	err := LoadKeys("../../private.pem", "../../public.pem")
	if err != nil {
		t.Fatalf("failed to load keys: %v", err)
	}

	// Generate a token
	tokenStr, err := GenerateToken("test@example.com")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	// Verify the token
	claims, err := VerifyToken(tokenStr)
	if err != nil {
		t.Fatalf("failed to verify token: %v", err)
	}

	// Assert the claims
	if claims.Email != "test@example.com" {
		t.Errorf("expected email %q, got %q", "test@example.com", claims.Email)
	}

	t.Logf("✅ Token verified successfully for %s", claims.Email)
}
