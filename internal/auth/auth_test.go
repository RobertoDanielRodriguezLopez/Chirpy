package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTRoundTrip(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "my-secret", time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	gotID, err := ValidateJWT(token, "my-secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotID != userID {
		t.Errorf("got %v, want %v", gotID, userID)
	}
}

func TestJWTExpired(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "my-secret", -time.Hour)
	if err != nil {
		t.Fatalf("making the token should still succeed")
	}
	_, err = ValidateJWT(token, "my-secret")
	if err == nil {
		t.Errorf("expected expired token to be rejected")
	}
}

func TestJWTWrongSecret(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "my-secret", time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = ValidateJWT(token, "my-secret-b")
	if err == nil {
		t.Errorf("expected wrong secret to be rejected")
	}
}
