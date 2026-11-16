package service

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"smartchef/internal/domain"
)

func TestVerifyEmailCallsRepository(t *testing.T) {
	store := &fakeRegistrationStore{}
	codeHasher := newTestEmailCodeHasher(t)

	svc := NewAuthService(
		store,
		&fakeHasher{},
		codeHasher,
		&fakeEmailSender{},
	)

	err := svc.VerifyEmail(
		context.Background(),
		"  Test@Example.COM ",
		"001234",
	)

	if err != nil {
		t.Fatalf("verify email: %v", err)
	}

	if store.verifyCalls != 1 {
		t.Fatal("expected one repository call")
	}

	if store.verifyEmail != "test@example.com" {
		t.Fatal("email was not normalized")
	}

	expectedHash := codeHasher.Hash(
		"test@example.com",
		"001234",
	)

	if !bytes.Equal(store.verifyHash, expectedHash) {
		t.Fatal("incorrect HMAC passed to repository")
	}
}

func TestVerifyEmailRejectsInvalidFormat(t *testing.T) {
	codes := []string{
		"",
		"12345",
		"1234567",
		"12a456",
		"12 456",
	}

	for _, code := range codes {
		store := &fakeRegistrationStore{}

		svc := NewAuthService(
			store,
			&fakeHasher{},
			newTestEmailCodeHasher(t),
			&fakeEmailSender{},
		)

		err := svc.VerifyEmail(
			context.Background(),
			"test@example.com",
			code,
		)

		if !errors.Is(
			err,
			domain.ErrInvalidVerificationCode,
		) {
			t.Fatalf("expected invalid code error for %q", code)
		}

		if store.verifyCalls != 0 {
			t.Fatal("invalid format reached repository")
		}
	}
}

func TestVerifyEmailHandlesInvalidCode(t *testing.T) {
	store := &fakeRegistrationStore{
		verifyErr: domain.ErrInvalidVerificationCode,
	}

	svc := NewAuthService(
		store,
		&fakeHasher{},
		newTestEmailCodeHasher(t),
		&fakeEmailSender{},
	)

	err := svc.VerifyEmail(
		context.Background(),
		"test@example.com",
		"123456",
	)

	if !errors.Is(err, domain.ErrInvalidVerificationCode) {
		t.Fatal("expected invalid verification code error")
	}
}

func TestVerifyEmailRepositoryFailure(t *testing.T) {
	databaseErr := errors.New("database unavailable")

	store := &fakeRegistrationStore{
		verifyErr: databaseErr,
	}

	svc := NewAuthService(
		store,
		&fakeHasher{},
		newTestEmailCodeHasher(t),
		&fakeEmailSender{},
	)

	err := svc.VerifyEmail(
		context.Background(),
		"test@example.com",
		"123456",
	)

	if !errors.Is(err, databaseErr) {
		t.Fatal("repository error was not propagated")
	}
}
