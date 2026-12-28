package auth

import (
	"testing"
	"time"
)

const testSecret = "test-secret"

func TestGenerateAndParseToken(t *testing.T) {
	token, _, err := generateToken(42, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("generateToken: %v", err)
	}

	claims, err := parseToken(token, testSecret)
	if err != nil {
		t.Fatalf("parseToken: %v", err)
	}
	if claims.UserID != 42 {
		t.Fatalf("UserID = %d, want 42", claims.UserID)
	}
}

func TestParseTokenRejectsWrongSecret(t *testing.T) {
	token, _, err := generateToken(1, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("generateToken: %v", err)
	}

	if _, err := parseToken(token, "otro-secret"); err == nil {
		t.Fatal("parseToken con secreto incorrecto debería fallar")
	}
}

func TestParseTokenRejectsExpiredToken(t *testing.T) {
	token, _, err := generateToken(1, testSecret, -time.Minute)
	if err != nil {
		t.Fatalf("generateToken: %v", err)
	}

	if _, err := parseToken(token, testSecret); err == nil {
		t.Fatal("parseToken con token expirado debería fallar")
	}
}
