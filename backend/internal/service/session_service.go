package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"smartchef/internal/domain"
)

const refreshSessionTTL = 7 * 24 * time.Hour

type LoginCredentialsChecker interface {
	CheckCredentials(
		ctx context.Context,
		email, password string,
	) (int64, error)
}

type SessionStore interface {
	Create(
		ctx context.Context,
		session *domain.AuthSession,
	) error

	Rotate(
		ctx context.Context,
		sessionID string,
		presentedHash []byte,
		newHash []byte,
	) (int64, time.Time, error)

	Revoke(
		ctx context.Context,
		sessionID string,
		presentedHash []byte,
	) error
}

type AccessTokenSigner interface {
	Sign(userID int64, sessionID string) (string, error)
}

type SessionTokens struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type SessionService struct {
	credentials LoginCredentialsChecker
	sessions    SessionStore
	access      AccessTokenSigner
}

func NewSessionService(
	credentials LoginCredentialsChecker,
	sessions SessionStore,
	access AccessTokenSigner,
) *SessionService {
	return &SessionService{
		credentials: credentials,
		sessions:    sessions,
		access:      access,
	}
}

func (s *SessionService) Login(
	ctx context.Context,
	email, password string,
) (SessionTokens, error) {
	userID, err := s.credentials.CheckCredentials(
		ctx, email, password,
	)
	if err != nil {
		return SessionTokens{}, err
	}

	sessionID, err := generateSessionID()
	if err != nil {
		return SessionTokens{}, err
	}

	refreshToken, err := generateRefreshToken(sessionID)
	if err != nil {
		return SessionTokens{}, err
	}

	_, refreshHash, err := parseRefreshToken(refreshToken)
	if err != nil {
		return SessionTokens{}, err
	}

	accessToken, err := s.access.Sign(userID, sessionID)
	if err != nil {
		return SessionTokens{}, fmt.Errorf(
			"issue access token: %w", err,
		)
	}

	now := time.Now().UTC()
	expiresAt := now.Add(refreshSessionTTL)

	session := &domain.AuthSession{
		ID:               sessionID,
		UserID:           userID,
		RefreshTokenHash: refreshHash,
		CreatedAt:        now,
		ExpiresAt:        expiresAt,
	}

	if err := s.sessions.Create(ctx, session); err != nil {
		return SessionTokens{}, fmt.Errorf(
			"save auth session: %w", err,
		)
	}

	return SessionTokens{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: expiresAt,
	}, nil
}

func (s *SessionService) Refresh(
	ctx context.Context,
	oldRefreshToken string,
) (SessionTokens, error) {
	sessionID, oldHash, err := parseRefreshToken(
		oldRefreshToken,
	)
	if err != nil {
		return SessionTokens{}, domain.ErrInvalidRefreshToken
	}

	newRefreshToken, err := generateRefreshToken(sessionID)
	if err != nil {
		return SessionTokens{}, fmt.Errorf(
			"generate next refresh token: %w", err,
		)
	}

	_, newHash, err := parseRefreshToken(newRefreshToken)
	if err != nil {
		return SessionTokens{}, err
	}

	userID, expiresAt, err := s.sessions.Rotate(
		ctx,
		sessionID,
		oldHash,
		newHash,
	)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) {
			return SessionTokens{}, domain.ErrInvalidRefreshToken
		}

		return SessionTokens{}, fmt.Errorf(
			"rotate refresh token: %w", err,
		)
	}

	accessToken, err := s.access.Sign(userID, sessionID)
	if err != nil {
		return SessionTokens{}, fmt.Errorf(
			"issue refreshed access token: %w", err,
		)
	}

	return SessionTokens{
		AccessToken:      accessToken,
		RefreshToken:     newRefreshToken,
		RefreshExpiresAt: expiresAt,
	}, nil
}

func (s *SessionService) Logout(
	ctx context.Context,
	rawRefreshToken string,
) error {
	sessionID, tokenHash, err := parseRefreshToken(
		rawRefreshToken,
	)
	if err != nil {
		return nil
	}

	if err := s.sessions.Revoke(
		ctx,
		sessionID,
		tokenHash,
	); err != nil {
		return fmt.Errorf("logout session: %w", err)
	}

	return nil
}
