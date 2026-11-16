package service

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func newTestJWTManager(t *testing.T, keyByte byte) *JWTManager {
	t.Helper()

	secret := base64.StdEncoding.EncodeToString(
		bytes.Repeat([]byte{keyByte}, 32),
	)

	manager, err := NewJWTManager(secret)
	if err != nil {
		t.Fatal(err)
	}

	return manager
}

func TestJWTSignAndValidate(t *testing.T) {
	manager := newTestJWTManager(t, 42)

	raw, err := manager.Sign(
		17,
		"1234567890abcdef1234567890abcdef",
	)
	if err != nil {
		t.Fatal(err)
	}

	userID, sessionID, err := manager.Validate(raw)
	if err != nil {
		t.Fatal(err)
	}

	if userID != 17 {
		t.Fatalf("unexpected user ID: %d", userID)
	}

	if sessionID != "1234567890abcdef1234567890abcdef" {
		t.Fatalf("unexpected session ID: %s", sessionID)
	}
}

func TestJWTRejectsWrongSigningKey(t *testing.T) {
	issuer := newTestJWTManager(t, 42)
	verifier := newTestJWTManager(t, 43)

	raw, err := issuer.Sign(17, "test-session")
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = verifier.Validate(raw)

	if err == nil {
		t.Fatal("JWT with incorrect signature was accepted")
	}
}

func TestJWTRejectsMalformedToken(t *testing.T) {
	manager := newTestJWTManager(t, 42)

	_, _, err := manager.Validate("not-a-jwt")
	if err == nil {
		t.Fatal("malformed JWT was accepted")
	}
}
