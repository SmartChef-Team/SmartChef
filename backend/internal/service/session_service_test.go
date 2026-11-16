package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"smartchef/internal/domain"
)

type fakeCredentialsChecker struct {
	userID int64
	err    error
}

func (f *fakeCredentialsChecker) CheckCredentials(
	_ context.Context,
	_, _ string,
) (int64, error) {
	return f.userID, f.err
}

type fakeSessionStore struct {
	created       *domain.AuthSession
	rotateUserID  int64
	rotateExpires time.Time
	rotateErr     error
	oldHash       []byte
	newHash       []byte
	revokeCalled  bool
	revokeHash    []byte
}

func (f *fakeSessionStore) Create(
	_ context.Context,
	session *domain.AuthSession,
) error {
	f.created = session
	return nil
}

func (f *fakeSessionStore) Rotate(
	_ context.Context,
	_ string,
	oldHash, newHash []byte,
) (int64, time.Time, error) {
	f.oldHash = append([]byte(nil), oldHash...)
	f.newHash = append([]byte(nil), newHash...)

	return f.rotateUserID, f.rotateExpires, f.rotateErr
}

func (f *fakeSessionStore) Revoke(
	_ context.Context,
	_ string,
	tokenHash []byte,
) error {
	f.revokeCalled = true
	f.revokeHash = append([]byte(nil), tokenHash...)
	return nil
}

type fakeAccessSigner struct{}

func (fakeAccessSigner) Sign(
	_ int64,
	_ string,
) (string, error) {
	return "test-access-token", nil
}

func TestSessionLoginCreatesSession(t *testing.T) {
	store := &fakeSessionStore{}

	svc := NewSessionService(
		&fakeCredentialsChecker{userID: 17},
		store,
		fakeAccessSigner{},
	)

	tokens, err := svc.Login(
		context.Background(),
		"test@example.com",
		"StrongPassword12345",
	)
	if err != nil {
		t.Fatal(err)
	}

	if tokens.AccessToken != "test-access-token" {
		t.Fatal("access token was not issued")
	}

	if store.created == nil || store.created.UserID != 17 {
		t.Fatal("session was not created")
	}

	sessionID, hash, err := parseRefreshToken(
		tokens.RefreshToken,
	)
	if err != nil {
		t.Fatal(err)
	}

	if sessionID != store.created.ID {
		t.Fatal("refresh token has incorrect session ID")
	}

	if !bytes.Equal(hash, store.created.RefreshTokenHash) {
		t.Fatal("stored refresh hash does not match token")
	}

	if store.created.ExpiresAt.Sub(
		store.created.CreatedAt,
	) != refreshSessionTTL {
		t.Fatal("unexpected session lifetime")
	}
}

func TestSessionLoginRejectsInvalidCredentials(t *testing.T) {
	store := &fakeSessionStore{}

	svc := NewSessionService(
		&fakeCredentialsChecker{
			err: domain.ErrInvalidCredentials,
		},
		store,
		fakeAccessSigner{},
	)

	_, err := svc.Login(
		context.Background(),
		"test@example.com",
		"incorrect",
	)

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatal("expected invalid credentials")
	}

	if store.created != nil {
		t.Fatal("session created for invalid credentials")
	}
}

func TestSessionRefreshRotatesToken(t *testing.T) {
	sessionID, err := generateSessionID()
	if err != nil {
		t.Fatal(err)
	}

	original, err := generateRefreshToken(sessionID)
	if err != nil {
		t.Fatal(err)
	}

	store := &fakeSessionStore{
		rotateUserID:  17,
		rotateExpires: time.Now().Add(time.Hour),
	}

	svc := NewSessionService(
		&fakeCredentialsChecker{},
		store,
		fakeAccessSigner{},
	)

	tokens, err := svc.Refresh(
		context.Background(),
		original,
	)
	if err != nil {
		t.Fatal(err)
	}

	if tokens.RefreshToken == original {
		t.Fatal("refresh token was not rotated")
	}

	newSessionID, _, err := parseRefreshToken(
		tokens.RefreshToken,
	)
	if err != nil {
		t.Fatal(err)
	}

	if newSessionID != sessionID {
		t.Fatal("rotation changed session identity")
	}

	if bytes.Equal(store.oldHash, store.newHash) {
		t.Fatal("new refresh hash must differ")
	}
}

func TestSessionRefreshRejectsMalformedToken(t *testing.T) {
	svc := NewSessionService(
		&fakeCredentialsChecker{},
		&fakeSessionStore{},
		fakeAccessSigner{},
	)

	_, err := svc.Refresh(
		context.Background(),
		"invalid-refresh-token",
	)

	if !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatal("malformed refresh token was accepted")
	}
}

func TestSessionLogoutRevokesSession(t *testing.T) {
	sessionID, err := generateSessionID()
	if err != nil {
		t.Fatal(err)
	}

	refreshToken, err := generateRefreshToken(sessionID)
	if err != nil {
		t.Fatal(err)
	}

	store := &fakeSessionStore{}

	svc := NewSessionService(
		&fakeCredentialsChecker{},
		store,
		fakeAccessSigner{},
	)

	if err := svc.Logout(
		context.Background(),
		refreshToken,
	); err != nil {
		t.Fatal(err)
	}

	if !store.revokeCalled || len(store.revokeHash) != 32 {
		t.Fatal("session was not revoked")
	}
}
