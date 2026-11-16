package service

import (
	"strings"
	"testing"
)

func TestArgon2idHashAndVerify(t *testing.T) {
	hasher := Argon2idHasher{}
	password := "ThisIsALongTestPassword#42"

	hash1, err := hasher.Hash(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	hash2, err := hasher.Hash(password)
	if err != nil {
		t.Fatalf("hash password second time: %v", err)
	}

	if hash1 == hash2 {
		t.Fatal("hashes with different salts should differ")
	}

	if !strings.HasPrefix(hash1, "$argon2id$") {
		t.Fatal("unexpected password hash format")
	}

	if strings.Contains(hash1, password) {
		t.Fatal("plaintext password appeared in stored hash")
	}

	ok, err := hasher.Verify(password, hash1)
	if err != nil || !ok {
		t.Fatalf("verification of correct password failed: ok=%v err=%v", ok, err)
	}

	ok, err = hasher.Verify("WrongPassword#123", hash1)
	if err != nil || ok {
		t.Fatalf("incorrect password accepted: ok=%v err=%v", ok, err)
	}
}

func TestArgon2idVerifyRejectsLegacyPseudoHash(t *testing.T) {
	_, err := (Argon2idHasher{}).Verify("secret", "hash_secret")
	if err == nil {
		t.Fatal("expected invalid stored hash error")
	}
}
