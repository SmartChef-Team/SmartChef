package service

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory      uint32 = 19 * 1024
	argonIterations  uint32 = 2
	argonParallelism uint8  = 1
	argonSaltSize           = 16
	argonKeySize            = 32
)

var ErrInvalidPasswordHash = errors.New("invalid password hash format") //Добавить в errors.go?

type Argon2idHasher struct{}

func (Argon2idHasher) Hash(password string) (string, error) {
	salt := make([]byte, argonSaltSize)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	key := argon2.IDKey(
		[]byte(password),
		salt,
		argonIterations,
		argonMemory,
		argonParallelism,
		argonKeySize,
	)

	enc := base64.RawStdEncoding

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonIterations,
		argonParallelism,
		enc.EncodeToString(salt),
		enc.EncodeToString(key),
	), nil
}

func (Argon2idHasher) Verify(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")

	if len(parts) != 6 ||
		parts[0] != "" ||
		parts[1] != "argon2id" {
		return false, ErrInvalidPasswordHash
	}

	versionString, ok := strings.CutPrefix(parts[2], "v=")
	if !ok {
		return false, ErrInvalidPasswordHash
	}

	version, err := strconv.ParseUint(versionString, 10, 32)
	if err != nil || version != uint64(argon2.Version) {
		return false, ErrInvalidPasswordHash
	}

	params := strings.Split(parts[3], ",")
	if len(params) != 3 {
		return false, ErrInvalidPasswordHash
	}

	parseParam := func(value, prefix string) (uint64, error) {
		raw, ok := strings.CutPrefix(value, prefix)
		if !ok {
			return 0, ErrInvalidPasswordHash
		}

		return strconv.ParseUint(raw, 10, 32)
	}

	memory, err := parseParam(params[0], "m=")
	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	iterations, err := parseParam(params[1], "t=")
	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	parallelism, err := parseParam(params[2], "p=")
	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	if memory < 8*parallelism ||
		memory > 256*1024 ||
		iterations < 1 ||
		iterations > 10 ||
		parallelism < 1 ||
		parallelism > 16 {
		return false, ErrInvalidPasswordHash
	}

	enc := base64.RawStdEncoding

	salt, err := enc.DecodeString(parts[4])
	if err != nil || len(salt) < 16 || len(salt) > 64 {
		return false, ErrInvalidPasswordHash
	}

	key, err := enc.DecodeString(parts[5])
	if err != nil || len(key) < 16 || len(key) > 64 {
		return false, ErrInvalidPasswordHash
	}

	computed := argon2.IDKey(
		[]byte(password),
		salt,
		uint32(iterations),
		uint32(memory),
		uint8(parallelism),
		uint32(len(key)),
	)

	return subtle.ConstantTimeCompare(key, computed) == 1, nil
}
