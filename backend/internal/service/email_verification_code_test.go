package service

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"testing"
)

func TestGenerateEmailVerificationCode(t *testing.T) {
	valid := regexp.MustCompile(`^[0-9]{6}$`)

	for i := 0; i < 100; i++ {
		code, err := generateEmailVerificationCode()
		if err != nil {
			t.Fatalf("generate code: %v", err)
		}

		if !valid.MatchString(code) {
			t.Fatalf("invalid code format: %q", code)
		}
	}
}

func TestEmailCodeHasher(t *testing.T) {
	secret := base64.StdEncoding.EncodeToString(
		bytes.Repeat([]byte{42}, 32),
	)

	hasher, err := NewEmailCodeHasher(secret)
	if err != nil {
		t.Fatal(err)
	}

	codeHash := hasher.Hash(
		" Test@Example.com ",
		"001234",
	)

	if len(codeHash) != 32 {
		t.Fatalf(
			"unexpected hash length: %d",
			len(codeHash),
		)
	}

	if !hasher.Verify(
		"test@example.com",
		"001234",
		codeHash,
	) {
		t.Fatal("correct code was rejected")
	}

	if hasher.Verify(
		"test@example.com",
		"001235",
		codeHash,
	) {
		t.Fatal("incorrect code was accepted")
	}

	if hasher.Verify(
		"another@example.com",
		"001234",
		codeHash,
	) {
		t.Fatal("code accepted for another email")
	}
}

func TestEmailCodeHasherRejectsWeakKey(t *testing.T) {
	secret := base64.StdEncoding.EncodeToString(
		[]byte("weak"),
	)

	_, err := NewEmailCodeHasher(secret)

	if err == nil {
		t.Fatal("expected invalid secret key error")
	}
}
