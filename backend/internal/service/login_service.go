package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"smartchef/internal/domain"
)

type LoginUserReader interface {
	GetByEmail(
		ctx context.Context,
		email string,
	) (*domain.User, error)
}

type LoginPasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) (bool, error)
}

type LoginService struct {
	users     LoginUserReader
	passwords LoginPasswordHasher
	dummyHash string
}

func NewLoginService(
	users LoginUserReader,
	passwords LoginPasswordHasher,
) (*LoginService, error) {
	dummyHash, err := passwords.Hash(
		"SmartChef internal dummy password",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"prepare login password check: %w",
			err,
		)
	}

	return &LoginService{
		users:     users,
		passwords: passwords,
		dummyHash: dummyHash,
	}, nil
}

func (s *LoginService) CheckCredentials(
	ctx context.Context,
	email string,
	password string,
) (int64, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return 0, fmt.Errorf(
			"find login user: %w",
			err,
		)
	}

	if user == nil {
		_, err := s.passwords.Verify(
			password,
			s.dummyHash,
		)
		if err != nil {
			return 0, fmt.Errorf(
				"perform dummy password check: %w",
				err,
			)
		}

		return 0, domain.ErrInvalidCredentials
	}

	passwordMatches, err := s.passwords.Verify(
		password,
		user.PasswordHash,
	)

	if err != nil {
		if errors.Is(err, ErrInvalidPasswordHash) {
			return 0, domain.ErrInvalidCredentials
		}

		return 0, fmt.Errorf(
			"verify login password: %w",
			err,
		)
	}

	if !passwordMatches {
		return 0, domain.ErrInvalidCredentials
	}

	if user.EmailVerifiedAt == nil {
		return 0, domain.ErrEmailNotVerified
	}

	return user.ID, nil
}
