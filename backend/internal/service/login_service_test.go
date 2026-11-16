package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"smartchef/internal/domain"
)

type fakeLoginUserReader struct {
	user  *domain.User
	err   error
	email string
}

func (f *fakeLoginUserReader) GetByEmail(
	_ context.Context,
	email string,
) (*domain.User, error) {
	f.email = email
	return f.user, f.err
}

type fakeLoginPasswordHasher struct {
	hashCalls   int
	verifyCalls int
	hashErr     error
	verifyErr   error
}

func (f *fakeLoginPasswordHasher) Hash(
	_ string,
) (string, error) {
	f.hashCalls++

	if f.hashErr != nil {
		return "", f.hashErr
	}

	return "dummy-hash", nil
}

func (f *fakeLoginPasswordHasher) Verify(
	password, encoded string,
) (bool, error) {
	f.verifyCalls++

	if f.verifyErr != nil {
		return false, f.verifyErr
	}

	if encoded == "dummy-hash" {
		return false, nil
	}

	if encoded == "stored-hash" {
		return password == "correct-password", nil
	}

	return false, ErrInvalidPasswordHash
}

func TestLoginVerifiedUser(t *testing.T) {
	now := time.Now()

	repo := &fakeLoginUserReader{
		user: &domain.User{
			ID:              7,
			PasswordHash:    "stored-hash",
			EmailVerifiedAt: &now,
		},
	}

	passwords := &fakeLoginPasswordHasher{}

	svc, err := NewLoginService(repo, passwords)
	if err != nil {
		t.Fatal(err)
	}

	id, err := svc.CheckCredentials(
		context.Background(),
		" Test@Example.COM ",
		"correct-password",
	)

	if err != nil || id != 7 {
		t.Fatalf("id=%d err=%v", id, err)
	}

	if repo.email != "test@example.com" {
		t.Errorf("unexpected email: %q", repo.email)
	}

	if passwords.verifyCalls != 1 {
		t.Fatal("expected one password verification")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	now := time.Now()

	repo := &fakeLoginUserReader{
		user: &domain.User{
			ID:              7,
			PasswordHash:    "stored-hash",
			EmailVerifiedAt: &now,
		},
	}

	svc, err := NewLoginService(
		repo,
		&fakeLoginPasswordHasher{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.CheckCredentials(
		context.Background(),
		"test@example.com",
		"wrong-password",
	)

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoginUnknownEmailChecksDummyPassword(t *testing.T) {
	repo := &fakeLoginUserReader{}
	passwords := &fakeLoginPasswordHasher{}

	svc, err := NewLoginService(repo, passwords)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.CheckCredentials(
		context.Background(),
		"nobody@example.com",
		"some-password",
	)

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("unexpected error: %v", err)
	}

	if passwords.verifyCalls != 1 {
		t.Fatal("dummy password was not checked")
	}
}

func TestLoginRejectsUnverifiedEmail(t *testing.T) {
	repo := &fakeLoginUserReader{
		user: &domain.User{
			ID:           7,
			PasswordHash: "stored-hash",
		},
	}

	svc, err := NewLoginService(
		repo,
		&fakeLoginPasswordHasher{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.CheckCredentials(
		context.Background(),
		"test@example.com",
		"correct-password",
	)

	if !errors.Is(err, domain.ErrEmailNotVerified) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoginRepositoryFailure(t *testing.T) {
	repo := &fakeLoginUserReader{
		err: errors.New("database unavailable"),
	}

	svc, err := NewLoginService(
		repo,
		&fakeLoginPasswordHasher{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.CheckCredentials(
		context.Background(),
		"test@example.com",
		"password",
	)

	if !errors.Is(err, repo.err) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoginRejectsLegacyHash(t *testing.T) {
	repo := &fakeLoginUserReader{
		user: &domain.User{
			PasswordHash: "hash_password",
		},
	}

	svc, err := NewLoginService(
		repo,
		&fakeLoginPasswordHasher{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.CheckCredentials(
		context.Background(),
		"test@example.com",
		"password",
	)

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoginFailsIfDummyHashCannotBeCreated(t *testing.T) {
	passwords := &fakeLoginPasswordHasher{
		hashErr: errors.New("random generator failed"),
	}

	_, err := NewLoginService(
		&fakeLoginUserReader{},
		passwords,
	)

	if err == nil {
		t.Fatal("expected initialization error")
	}
}
