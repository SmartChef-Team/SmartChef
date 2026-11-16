package domain

import "errors"

var (
	ErrEmailAlreadyExist = errors.New("email already exist")

	ErrVerificationEmailNotSent = errors.New("verification email could not be sent")

	ErrInvalidVerificationCode = errors.New("invalid or expired verification code")

	ErrVerificationCodeCollision = errors.New("generated verification code matches previous code")

	ErrInvalidCredentials = errors.New("invalid email or password")

	ErrEmailNotVerified = errors.New("email is not verified")

	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)
