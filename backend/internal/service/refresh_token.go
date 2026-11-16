package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var ErrMalformedRefreshToken = errors.New(
	"malformed refresh token",
)

func generateSessionID() (string, error) {
	random := make([]byte, 16)

	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate session ID: %w", err)
	}

	return hex.EncodeToString(random), nil
}

func generateRefreshToken(sessionID string) (string, error) {
	secret := make([]byte, 32)

	if _, err := rand.Read(secret); err != nil {
		return "", fmt.Errorf("generate refresh secret: %w", err)
	}

	return sessionID + "." +
		base64.RawURLEncoding.EncodeToString(secret), nil
}

func parseRefreshToken(raw string) (
	string,
	[]byte,
	error,
) {
	parts := strings.Split(raw, ".")
	if len(parts) != 2 {
		return "", nil, ErrMalformedRefreshToken
	}

	sessionIDBytes, err := hex.DecodeString(parts[0])
	if err != nil || len(sessionIDBytes) != 16 {
		return "", nil, ErrMalformedRefreshToken
	}

	secretBytes, err := base64.RawURLEncoding.DecodeString(
		parts[1],
	)
	if err != nil || len(secretBytes) != 32 {
		return "", nil, ErrMalformedRefreshToken
	}

	digest := sha256.Sum256([]byte(raw))

	return parts[0], digest[:], nil
}
