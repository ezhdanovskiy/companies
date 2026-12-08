package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetJWTKey(t *testing.T) {
	originalKey := jwtKey
	defer func() {
		jwtKey = originalKey
	}()

	newKey := "test-secret-key"
	SetJWTKey(newKey)
	assert.Equal(t, newKey, jwtKey)
}

func TestGenerateJWT(t *testing.T) {
	email := "test@example.com"
	username := "testuser"

	token, err := GenerateJWT(email, username)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Parse the token to verify its contents
	parsedToken, err := jwt.ParseWithClaims(token, &JWTClaim{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtKey), nil
	})
	require.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	claims, ok := parsedToken.Claims.(*JWTClaim)
	require.True(t, ok)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, username, claims.Username)
	require.NotNil(t, claims.ExpiresAt)
	assert.True(t, claims.ExpiresAt.After(time.Now()))
}

func TestValidateToken_Valid(t *testing.T) {
	email := "test@example.com"
	username := "testuser"

	token, err := GenerateJWT(email, username)
	require.NoError(t, err)

	err = ValidateToken(token)
	assert.NoError(t, err)
}

func TestValidateToken_Invalid(t *testing.T) {
	err := ValidateToken("invalid.token.here")
	assert.Error(t, err)
}

func TestValidateToken_WrongSignature(t *testing.T) {
	// Create a token with a different key
	expirationTime := time.Now().Add(1 * time.Hour)
	claims := &JWTClaim{
		Email:    "test@example.com",
		Username: "testuser",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("wrong-key"))
	require.NoError(t, err)

	err = ValidateToken(tokenString)
	assert.Error(t, err)
}

func TestValidateToken_Expired(t *testing.T) {
	// Create an expired token
	expirationTime := time.Now().Add(-1 * time.Hour) // Already expired
	claims := &JWTClaim{
		Email:    "test@example.com",
		Username: "testuser",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtKey))
	require.NoError(t, err)

	err = ValidateToken(tokenString)
	assert.Error(t, err)
	// Check that error message contains "expired"
	assert.True(t, strings.Contains(err.Error(), "expired"))
}

func TestValidateToken_EmptyFields(t *testing.T) {
	// Create a valid token but with empty Email and Username fields
	expirationTime := time.Now().Add(1 * time.Hour)
	claims := &JWTClaim{
		Email:    "",
		Username: "",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtKey))
	require.NoError(t, err)

	// The current implementation doesn't validate if Email/Username are empty,
	// so this should pass validation
	err = ValidateToken(tokenString)
	assert.NoError(t, err)
}

func TestValidateToken_NoExpiration(t *testing.T) {
	// A token without "exp" must be rejected (behaviour preserved from jwt-go v3)
	claims := &JWTClaim{
		Email:    "test@example.com",
		Username: "testuser",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtKey))
	require.NoError(t, err)

	err = ValidateToken(tokenString)
	assert.Error(t, err)
}

func TestValidateToken_IssuedInFuture(t *testing.T) {
	// A token with a future "iat" must be rejected (behaviour preserved from jwt-go v3)
	claims := &JWTClaim{
		Email:    "test@example.com",
		Username: "testuser",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtKey))
	require.NoError(t, err)

	err = ValidateToken(tokenString)
	assert.Error(t, err)
}
