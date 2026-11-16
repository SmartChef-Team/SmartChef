package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

const maxVerificationCode = 1_000_000

func generateEmailVerificationCode() (string, error) {
	n, err := rand.Int(
		rand.Reader,
		big.NewInt(maxVerificationCode),
	)
	if err != nil {
		return "", fmt.Errorf(
			"generate verification code: %w",
			err,
		)
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

type EmailCodeHasher struct {
	key []byte
}

func NewEmailCodeHasher(
	secretBase64 string,
) (*EmailCodeHasher, error) {
	key, err := base64.StdEncoding.DecodeString(
		strings.TrimSpace(secretBase64),
	)

	if err != nil || len(key) != 32 {
		return nil, errors.New(
			"EMAIL_CODE_HMAC_KEY must be base64 of 32 random bytes",
		)
	}

	return &EmailCodeHasher{key: key}, nil
}

func (h *EmailCodeHasher) Hash(email, code string) []byte {
	mac := hmac.New(sha256.New, h.key)

	mac.Write([]byte("smartchef:email-verification:v1\x00"))
	mac.Write([]byte(strings.ToLower(strings.TrimSpace(email))))
	mac.Write([]byte{0})
	mac.Write([]byte(code))

	return mac.Sum(nil)
}

func (h *EmailCodeHasher) Verify(
	email, code string,
	storedHash []byte,
) bool {
	calculatedHash := h.Hash(email, code)
	return hmac.Equal(calculatedHash, storedHash)
}
