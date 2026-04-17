package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCheckPasswordHash(t *testing.T) {
	// First, we need to create some hashed passwords for testing
	password1 := "correctPassword123!"
	password2 := "anotherPassword456!"
	hash1, _ := HashPassword(password1)
	hash2, _ := HashPassword(password2)

	tests := []struct {
		name          string
		password      string
		hash          string
		wantErr       bool
		matchPassword bool
	}{
		{
			name:          "Correct password",
			password:      password1,
			hash:          hash1,
			wantErr:       false,
			matchPassword: true,
		},
		{
			name:          "Incorrect password",
			password:      "wrongPassword",
			hash:          hash1,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Password doesn't match different hash",
			password:      password1,
			hash:          hash2,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Empty password",
			password:      "",
			hash:          hash1,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Invalid hash",
			password:      password1,
			hash:          "invalidhash",
			wantErr:       true,
			matchPassword: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && match != tt.matchPassword {
				t.Errorf("CheckPasswordHash() expects %v, got %v", tt.matchPassword, match)
			}
		})
	}
}

func TestCheckJWT(t *testing.T) {
	uuid1, _ := uuid.NewRandom()
	uuid2, _ := uuid.NewRandom()
	tokenSecret := "MyTockenSecret123!"
	wrongSecret := "badSecret"
	duration, _ := time.ParseDuration("1h")
	durationInstant, _ := time.ParseDuration("0us")
	token1, _ := MakeJWT(uuid1, tokenSecret, duration)
	token1BadSecret, _ := MakeJWT(uuid1, wrongSecret, duration)
	token1Expired, _ := MakeJWT(uuid1, tokenSecret, durationInstant)
	token2, _ := MakeJWT(uuid2, tokenSecret, duration)

	tests := []struct {
		name       string
		uuid       uuid.UUID
		token      string
		wantErr    bool
		matchToken bool
	}{
		{
			name:       "Correct token",
			uuid:       uuid1,
			token:      token1,
			wantErr:    false,
			matchToken: true,
		},
		{
			name:       "Bad token",
			uuid:       uuid1,
			token:      "bad_token!!!",
			wantErr:    true,
			matchToken: false,
		},
		{
			name:       "Empty token",
			uuid:       uuid1,
			token:      "",
			wantErr:    true,
			matchToken: false,
		},
		{
			name:       "Valid token of a different user",
			uuid:       uuid1,
			token:      token2,
			wantErr:    false,
			matchToken: false,
		},
		{
			name:       "Different secret",
			uuid:       uuid1,
			token:      token1BadSecret,
			wantErr:    true,
			matchToken: false,
		},
		{
			name:       "Expired token",
			uuid:       uuid1,
			token:      token1Expired,
			wantErr:    true,
			matchToken: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result_uuid, err := ValidateJWT(tt.token, tokenSecret)
			if (err != nil) != tt.wantErr {
				t.Errorf("TestCheckJWT() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.matchToken && (result_uuid != tt.uuid) {
				t.Errorf("TestCheckJWT() expects %v, got %v", tt.uuid, result_uuid)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	correctToken := "aaabbbtoken"
	correctHeader := http.Header{
		"Content Type":  {"text/plain"},
		"Authorization": {"Bearer " + correctToken},
	}
	badHeaderMissingKey := http.Header{
		"Content Type": {"text/json"},
	}
	badHeaderEmptyToken := http.Header{
		"Content Type":  {"text/json"},
		"Authorization": {"Bearer "},
	}
	badHeaderBadToken := http.Header{
		"Content Type":  {"text/json"},
		"Authorization": {"asddfasg " + correctToken},
	}

	tests := []struct {
		name          string
		header        http.Header
		expectedToken string
		wantErr       bool
		matchToken    bool
	}{
		{
			name:          "Correct header",
			header:        correctHeader,
			expectedToken: correctToken,
			wantErr:       false,
			matchToken:    true,
		},
		{
			name:          "Missing key",
			header:        badHeaderMissingKey,
			expectedToken: "",
			wantErr:       true,
			matchToken:    false,
		},
		{
			name:          "Empty token",
			header:        badHeaderEmptyToken,
			expectedToken: "",
			wantErr:       false,
			matchToken:    false,
		},
		{
			name:          "Bad token",
			header:        badHeaderBadToken,
			expectedToken: "",
			wantErr:       true,
			matchToken:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GetBearerToken(tt.header)
			if (err != nil) != tt.wantErr {
				t.Errorf("TestCheckJWT() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.matchToken && (token != tt.expectedToken) {
				t.Errorf("TestCheckJWT() expects %v, got %v", tt.expectedToken, token)
			}
		})
	}
}
