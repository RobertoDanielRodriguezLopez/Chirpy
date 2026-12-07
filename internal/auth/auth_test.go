package auth

import (
	"net/http"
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

func TestGetBearerTokenValid(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer abc123")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "abc123" {
		t.Errorf("got %q, want %q", token, "abc123")
	}
}

func TestGetBearerTokenMissingHeader(t *testing.T) {
	headers := http.Header{}

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Errorf("expected missing header to return an error")
	}
}

func TestGetBearerTokenMissingPrefix(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic abc123")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Errorf("expected missing Bearer prefix to return an error")
	}
}

func TestGetBearerTokenEmptyToken(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer ")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Errorf("expected empty token to return an error")
	}
}
