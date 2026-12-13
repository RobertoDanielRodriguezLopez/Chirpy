package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return match, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := &jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return ss, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	header := headers.Get("Authorization")
	if header == "" {
		return "", fmt.Errorf("missing header")
	}

	prefix := "Bearer "
	rest := strings.TrimPrefix(header, prefix)
	if rest == header {
		return "", fmt.Errorf("bearer prefix not found")
	}

	token := strings.TrimSpace(rest)
	if token == "" {
		return "", fmt.Errorf("token is missing")
	}
	return token, nil
}

func MakeRefreshToken() string {
	generateToken := make([]byte, 32)
	_, err := rand.Read(generateToken)
	if err != nil {
		return ""
	}
	encoded := hex.EncodeToString(generateToken)
	return encoded
}

func GetAPIKey(headers http.Header) (string, error) {
	header := headers.Get("Authorization")
	if header == "" {
		return "", fmt.Errorf("missing header")
	}

	prefix := "ApiKey "
	rest := strings.TrimPrefix(header, prefix)
	if rest == header {
		return "", fmt.Errorf("api key prefix not found")
	}

	apikey := strings.TrimSpace(rest)
	if apikey == "" {
		return "", fmt.Errorf("token is missing")
	}
	return apikey, nil
}
