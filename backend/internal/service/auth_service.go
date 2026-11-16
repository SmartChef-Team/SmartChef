package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"smartchef/internal/domain"
)

const emailVerificationTTL = 10 * time.Minute

type RegistrationStore interface {
	CreateWithVerificationCode(
		ctx context.Context,
		user *domain.User,
		verification *domain.EmailVerificationToken,
	) error

	VerifyEmailCode(
		ctx context.Context,
		email string,
		codeHash []byte,
	) error

	ReissueVerificationCode(
		ctx context.Context,
		email string,
		newCodeHash []byte,
		ttl time.Duration,
	) (bool, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
}

type VerificationCodeHasher interface {
	Hash(email, code string) []byte
}

type AuthService struct {
	registrations  RegistrationStore
	passwordHasher PasswordHasher
	codeHasher     VerificationCodeHasher
	emailSender    VerificationEmailSender
}

func NewAuthService(
	registrations RegistrationStore,
	passwordHasher PasswordHasher,
	codeHasher VerificationCodeHasher,
	emailSender VerificationEmailSender,
) *AuthService {
	return &AuthService{
		registrations:  registrations,
		passwordHasher: passwordHasher,
		codeHasher:     codeHasher,
		emailSender:    emailSender,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	email, password string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))

	passwordHash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return fmt.Errorf(
			"hash registration password: %w",
			err,
		)
	}

	code, err := generateEmailVerificationCode()
	if err != nil {
		return fmt.Errorf(
			"generate verification code: %w",
			err,
		)
	}

	codeHash := s.codeHasher.Hash(email, code)

	now := time.Now().UTC()

	user := &domain.User{
		Email:        email,
		PasswordHash: passwordHash,
		FamilySize:   nil,
	}

	verification := &domain.EmailVerificationToken{
		TokenHash:      codeHash,
		CreatedAt:      now,
		ExpiresAt:      now.Add(emailVerificationTTL),
		FailedAttempts: 0,
	}

	err = s.registrations.CreateWithVerificationCode(
		ctx,
		user,
		verification,
	)

	if err != nil {
		if errors.Is(err, domain.ErrEmailAlreadyExist) {
			return domain.ErrEmailAlreadyExist
		}

		return fmt.Errorf(
			"register unverified user: %w",
			err,
		)
	}

	err = s.emailSender.SendVerificationCode(
		ctx,
		email,
		code,
	)

	if err != nil {
		return fmt.Errorf(
			"%w: %v",
			domain.ErrVerificationEmailNotSent,
			err,
		)
	}

	return nil
}

func (s *AuthService) VerifyEmail(
	ctx context.Context,
	email, code string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))

	if len(code) != 6 {
		return domain.ErrInvalidVerificationCode
	}

	for _, char := range code {
		if char < '0' || char > '9' {
			return domain.ErrInvalidVerificationCode
		}
	}

	codeHash := s.codeHasher.Hash(email, code)

	err := s.registrations.VerifyEmailCode(
		ctx,
		email,
		codeHash,
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidVerificationCode) {
			return domain.ErrInvalidVerificationCode
		}

		return fmt.Errorf("verify email: %w", err)
	}

	return nil
}

func (s *AuthService) ResendVerificationCode(
	ctx context.Context,
	email string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))

	const maxGenerationAttempts = 5

	for attempt := 0; attempt < maxGenerationAttempts; attempt++ {
		code, err := generateEmailVerificationCode()
		if err != nil {
			return fmt.Errorf(
				"generate resend code: %w",
				err,
			)
		}

		codeHash := s.codeHasher.Hash(email, code)

		issued, err := s.registrations.ReissueVerificationCode(
			ctx,
			email,
			codeHash,
			emailVerificationTTL,
		)

		if errors.Is(err, domain.ErrVerificationCodeCollision) {
			continue
		}

		if err != nil {
			return fmt.Errorf(
				"reissue verification code: %w",
				err,
			)
		}

		if !issued {
			return nil
		}

		if err := s.emailSender.SendVerificationCode(
			ctx,
			email,
			code,
		); err != nil {
			return fmt.Errorf(
				"%w: %v",
				domain.ErrVerificationEmailNotSent,
				err,
			)
		}

		return nil
	}

	return errors.New(
		"could not generate a distinct verification code",
	)
}
