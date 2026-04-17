package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	currentTime := time.Now()

	// Create the Claims
	claims := &jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(currentTime),
		ExpiresAt: jwt.NewNumericDate(currentTime.Add(expiresIn)),
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}
	subject, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}
	return uuid.Parse(subject)
}

func GetFromHeaders(headers http.Header, key, prefix string) (string, error) {
	valueWithPrefix := headers.Get("Authorization")
	value, found := strings.CutPrefix(valueWithPrefix, prefix)
	if !found {
		return "", fmt.Errorf("incorrect %s header value: %s", key, valueWithPrefix)
	}
	return value, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	return GetFromHeaders(headers, "Authorization", "Bearer ")
}

func GetAPIKey(headers http.Header) (string, error) {
	return GetFromHeaders(headers, "Authorization", "ApiKey ")
}

func MakeRefreshToken() string {
	randValues := make([]byte, 32)
	rand.Read(randValues)
	return hex.EncodeToString(randValues)
}
