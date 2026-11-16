package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"regexp"
	"testing"
	"time"

	"smartchef/internal/domain"
)

type fakeRegistrationStore struct {
	user         *domain.User
	verification *domain.EmailVerificationToken
	calls        int
	err          error

	verifyCalls int
	verifyEmail string
	verifyHash  []byte
	verifyErr   error

	reissueCalls   int
	reissueEmail   string
	reissueHash    []byte
	reissueTTL     time.Duration
	reissueAllowed bool
	reissueErr     error
}

func (f *fakeRegistrationStore) CreateWithVerificationCode(
	_ context.Context,
	user *domain.User,
	verification *domain.EmailVerificationToken,
) error {
	f.calls++
	f.user = user
	f.verification = verification

	return f.err
}

func (f *fakeRegistrationStore) VerifyEmailCode(
	_ context.Context,
	email string,
	codeHash []byte,
) error {
	f.verifyCalls++
	f.verifyEmail = email
	f.verifyHash = append([]byte(nil), codeHash...)

	return f.verifyErr
}

type fakeHasher struct {
	lastPassword string
	err          error
}

func (f *fakeHasher) Hash(password string) (string, error) {
	f.lastPassword = password

	if f.err != nil {
		return "", f.err
	}

	return "$argon2id$mock-value", nil
}

type fakeEmailSender struct {
	store           *fakeRegistrationStore
	email           string
	code            string
	calls           int
	err             error
	savedBeforeSend bool
}

func (f *fakeEmailSender) SendVerificationCode(
	_ context.Context,
	email, code string,
) error {
	f.calls++
	f.email = email
	f.code = code

	if f.store != nil {
		f.savedBeforeSend = f.store.calls == 1 && f.store.err == nil
	}

	return f.err
}

func newTestEmailCodeHasher(t *testing.T) *EmailCodeHasher {
	t.Helper()

	secret := base64.StdEncoding.EncodeToString(
		bytes.Repeat([]byte{42}, 32),
	)

	hasher, err := NewEmailCodeHasher(secret)
	if err != nil {
		t.Fatalf("create test code hasher: %v", err)
	}

	return hasher
}

func TestRegisterCreatesUserAndSendsCode(t *testing.T) {
	store := &fakeRegistrationStore{}
	sender := &fakeEmailSender{store: store}
	hasher := newTestEmailCodeHasher(t)

	svc := NewAuthService(
		store,
		&fakeHasher{},
		hasher,
		sender,
	)

	before := time.Now().UTC()

	err := svc.Register(
		context.Background(),
		"  Test@Example.COM ",
		"LongPasswordIsValid123",
	)

	after := time.Now().UTC()

	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if store.calls != 1 || sender.calls != 1 {
		t.Fatal("expected one database operation and one email send")
	}

	if !sender.savedBeforeSend {
		t.Fatal("email must be sent after persistence")
	}

	if store.user == nil || store.verification == nil {
		t.Fatal("user and verification must both be created")
	}

	if store.user.Email != "test@example.com" ||
		sender.email != "test@example.com" {
		t.Fatal("email was not normalized")
	}

	if store.user.FamilySize != nil ||
		store.user.EmailVerifiedAt != nil {
		t.Fatal("new user must be unverified")
	}

	valid := regexp.MustCompile(`^[0-9]{6}$`)

	if !valid.MatchString(sender.code) {
		t.Fatal("expected a six-digit code")
	}

	if !hasher.Verify(
		sender.email,
		sender.code,
		store.verification.TokenHash,
	) {
		t.Fatal("stored HMAC does not match emailed code")
	}

	if store.verification.ExpiresAt.Sub(
		store.verification.CreatedAt,
	) != emailVerificationTTL {
		t.Fatal("unexpected code lifetime")
	}

	if store.verification.CreatedAt.Before(before) ||
		store.verification.CreatedAt.After(after) {
		t.Fatal("unexpected creation timestamp")
	}

	if store.verification.FailedAttempts != 0 ||
		store.verification.UsedAt != nil {
		t.Fatal("new code must be unused")
	}
}

func TestRegisterDuplicateDoesNotSendEmail(t *testing.T) {
	store := &fakeRegistrationStore{
		err: domain.ErrEmailAlreadyExist,
	}
	sender := &fakeEmailSender{}

	svc := NewAuthService(
		store,
		&fakeHasher{},
		newTestEmailCodeHasher(t),
		sender,
	)

	err := svc.Register(
		context.Background(),
		"test@example.com",
		"ValidPassword12345",
	)

	if !errors.Is(err, domain.ErrEmailAlreadyExist) {
		t.Fatal("expected duplicate email error")
	}

	if sender.calls != 0 {
		t.Fatal("must not send a new code for duplicate registration")
	}
}

func TestRegisterStopsWhenHashingFails(t *testing.T) {
	store := &fakeRegistrationStore{}
	sender := &fakeEmailSender{}

	svc := NewAuthService(
		store,
		&fakeHasher{err: errors.New("hash failed")},
		newTestEmailCodeHasher(t),
		sender,
	)

	err := svc.Register(
		context.Background(),
		"test@example.com",
		"ValidPassword12345",
	)

	if err == nil || store.calls != 0 || sender.calls != 0 {
		t.Fatal("registration must stop when hashing fails")
	}
}

func TestRegisterStoreErrorDoesNotSendEmail(t *testing.T) {
	store := &fakeRegistrationStore{
		err: errors.New("database unavailable"),
	}
	sender := &fakeEmailSender{}

	svc := NewAuthService(
		store,
		&fakeHasher{},
		newTestEmailCodeHasher(t),
		sender,
	)

	err := svc.Register(
		context.Background(),
		"test@example.com",
		"ValidPassword12345",
	)

	if err == nil || sender.calls != 0 {
		t.Fatal("must not send email after persistence failure")
	}
}

func TestRegisterEmailFailure(t *testing.T) {
	store := &fakeRegistrationStore{}
	sender := &fakeEmailSender{
		err: errors.New("provider unavailable"),
	}

	svc := NewAuthService(
		store,
		&fakeHasher{},
		newTestEmailCodeHasher(t),
		sender,
	)

	err := svc.Register(
		context.Background(),
		"test@example.com",
		"ValidPassword12345",
	)

	if !errors.Is(err, domain.ErrVerificationEmailNotSent) {
		t.Fatal("expected email delivery error")
	}

	if store.calls != 1 || sender.calls != 1 {
		t.Fatal("account should already be saved before email failure")
	}
}

func (f *fakeRegistrationStore) ReissueVerificationCode(
	_ context.Context,
	email string,
	newCodeHash []byte,
	ttl time.Duration,
) (bool, error) {
	f.reissueCalls++
	f.reissueEmail = email
	f.reissueHash = append([]byte(nil), newCodeHash...)
	f.reissueTTL = ttl

	return f.reissueAllowed, f.reissueErr
}
