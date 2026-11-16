package service

import "context"

type VerificationEmailSender interface {
	SendVerificationCode(
		ctx context.Context,
		email string,
		code string,
	) error
}
