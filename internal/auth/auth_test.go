package auth

import (
	"encoding/hex"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()
	secret := "super-secret-key"

	tests := []struct {
		name        string
		userID      uuid.UUID
		tokenSecret string
		expiresIn   time.Duration
		wantErr     bool
	}{
		{
			name:        "Valid token",
			userID:      userID,
			tokenSecret: secret,
			expiresIn:   time.Hour,
			wantErr:     false,
		},
		{
			name:        "Zero expiration",
			userID:      userID,
			tokenSecret: secret,
			expiresIn:   0,
			wantErr:     false,
		},
		{
			name:        "Negative expiration",
			userID:      userID,
			tokenSecret: secret,
			expiresIn:   -time.Hour,
			wantErr:     false,
		},
		{
			name:        "Empty secret",
			userID:      userID,
			tokenSecret: "",
			expiresIn:   time.Hour,
			wantErr:     false,
		},
		{
			name:        "Nil user ID",
			userID:      uuid.Nil,
			tokenSecret: secret,
			expiresIn:   time.Hour,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := time.Now()
			got, gotErr := MakeJWT(tt.userID, tt.tokenSecret, tt.expiresIn)
			after := time.Now()

			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("MakeJWT() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("MakeJWT() succeeded unexpectedly")
			}

			var claims jwt.RegisteredClaims
			token, err := jwt.ParseWithClaims(
				got,
				&claims,
				func(token *jwt.Token) (any, error) {
					return []byte(tt.tokenSecret), nil
				},
				jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
				jwt.WithoutClaimsValidation(),
			)
			if err != nil {
				t.Fatalf("failed to parse generated JWT: %v", err)
			}
			if !token.Valid {
				t.Fatal("generated JWT is not valid")
			}

			if claims.Issuer != "chirpy-access" {
				t.Errorf("Issuer = %q, want %q", claims.Issuer, "chirpy-access")
			}
			if claims.Subject != tt.userID.String() {
				t.Errorf("Subject = %q, want %q", claims.Subject, tt.userID.String())
			}
			if claims.IssuedAt == nil {
				t.Fatal("IssuedAt claim is nil")
			}
			if claims.IssuedAt.Time.Before(before.Truncate(time.Second)) || claims.IssuedAt.Time.After(after.Truncate(time.Second).Add(time.Second)) {
				t.Errorf("IssuedAt = %v, want between %v and %v", claims.IssuedAt.Time, before.Truncate(time.Second), after.Truncate(time.Second).Add(time.Second))
			}
			if claims.ExpiresAt == nil {
				t.Fatal("ExpiresAt claim is nil")
			}
			gotExp := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
			if diff := gotExp - tt.expiresIn; diff < -time.Second || diff > time.Second {
				t.Errorf("ExpiresAt - IssuedAt = %v, want %v (within 1s)", gotExp, tt.expiresIn)
			}
		})
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "super-secret-key"

	validToken, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("failed to create valid token: %v", err)
	}
	expiredToken, err := MakeJWT(userID, secret, -time.Hour)
	if err != nil {
		t.Fatalf("failed to create expired token: %v", err)
	}
	invalidSubjectToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   "not-a-uuid",
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to create token with invalid subject: %v", err)
	}
	emptySubjectToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to create token with empty subject: %v", err)
	}

	tests := []struct {
		name        string
		tokenString string
		tokenSecret string
		wantUserID  uuid.UUID
		wantErr     bool
	}{
		{
			name:        "Valid token",
			tokenString: validToken,
			tokenSecret: secret,
			wantUserID:  userID,
			wantErr:     false,
		},
		{
			name:        "Wrong secret",
			tokenString: validToken,
			tokenSecret: "wrong-secret",
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Expired token",
			tokenString: expiredToken,
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Malformed token",
			tokenString: "not-a-jwt",
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Empty token",
			tokenString: "",
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Invalid UUID subject",
			tokenString: invalidSubjectToken,
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Empty subject",
			tokenString: emptySubjectToken,
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUserID, err := ValidateJWT(tt.tokenString, tt.tokenSecret)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
			}
			if gotUserID != tt.wantUserID {
				t.Errorf("ValidateJWT() userID = %v, want %v", gotUserID, tt.wantUserID)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name      string
		headers   http.Header
		wantToken string
		wantErr   bool
	}{
		{
			name:      "Valid bearer token",
			headers:   http.Header{"Authorization": []string{"Bearer my-token"}},
			wantToken: "my-token",
			wantErr:   false,
		},
		{
			name:      "Lowercase bearer scheme",
			headers:   http.Header{"Authorization": []string{"bearer my-token"}},
			wantToken: "my-token",
			wantErr:   false,
		},
		{
			name:      "Extra whitespace",
			headers:   http.Header{"Authorization": []string{"  Bearer    my-token   "}},
			wantToken: "my-token",
			wantErr:   false,
		},
		{
			name:      "Nil headers",
			headers:   nil,
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Missing Authorization header",
			headers:   http.Header{},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Empty Authorization header",
			headers:   http.Header{"Authorization": []string{""}},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Whitespace-only Authorization header",
			headers:   http.Header{"Authorization": []string{"   "}},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Wrong auth scheme",
			headers:   http.Header{"Authorization": []string{"Basic abc123"}},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Missing token after Bearer",
			headers:   http.Header{"Authorization": []string{"Bearer"}},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Trailing space without token",
			headers:   http.Header{"Authorization": []string{"Bearer   "}},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Extra parts after token",
			headers:   http.Header{"Authorization": []string{"Bearer my-token extra"}},
			wantToken: "",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotToken, err := GetBearerToken(tt.headers)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
			}
			if gotToken != tt.wantToken {
				t.Errorf("GetBearerToken() token = %q, want %q", gotToken, tt.wantToken)
			}
		})
	}
}

func TestMakeRefreshToken(t *testing.T) {
	t.Run("Length and valid hex", func(t *testing.T) {
		token := MakeRefreshToken()
		if len(token) != 64 {
			t.Errorf("len(MakeRefreshToken()) = %d, want 64", len(token))
		}
		decoded, err := hex.DecodeString(token)
		if err != nil {
			t.Fatalf("MakeRefreshToken() returned invalid hex %q: %v", token, err)
		}
		if len(decoded) != 32 {
			t.Errorf("decoded token length = %d bytes, want 32", len(decoded))
		}
	})

	t.Run("Non-zero token", func(t *testing.T) {
		token := MakeRefreshToken()
		allZero := true
		for _, ch := range token {
			if ch != '0' {
				allZero = false
				break
			}
		}
		if allZero {
			t.Errorf("MakeRefreshToken() returned all-zero token %q", token)
		}
	})

	t.Run("Generates unique tokens", func(t *testing.T) {
		seen := make(map[string]struct{}, 100)
		for i := range 100 {
			token := MakeRefreshToken()
			if _, exists := seen[token]; exists {
				t.Fatalf("MakeRefreshToken() produced duplicate token %q on iteration %d", token, i)
			}
			seen[token] = struct{}{}
		}
	})
}
