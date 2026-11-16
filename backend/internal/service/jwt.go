package service

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	accessTokenTTL = 15 * time.Minute
	jwtIssuer      = "smartchef"
	jwtAudience    = "smartchef-api"
)

type AccessClaims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	key []byte
}

func NewJWTManager(secretBase64 string) (*JWTManager, error) {
	key, err := base64.StdEncoding.DecodeString(
		strings.TrimSpace(secretBase64),
	)
	if err != nil || len(key) != 32 {
		return nil, errors.New(
			"JWT_SECRET must contain 32 random bytes encoded as base64",
		)
	}

	return &JWTManager{key: key}, nil
}

func (m *JWTManager) Sign(
	userID int64,
	sessionID string,
) (string, error) {
	if userID <= 0 || sessionID == "" {
		return "", errors.New("invalid access token subject")
	}

	now := time.Now().UTC()

	claims := AccessClaims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			Issuer:    jwtIssuer,
			Audience:  jwt.ClaimStrings{jwtAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(
				now.Add(accessTokenTTL),
			),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(m.key)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signed, nil
}

func (m *JWTManager) Validate(
	raw string,
) (int64, string, error) {
	claims := &AccessClaims{}

	token, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(_ *jwt.Token) (interface{}, error) {
			return m.key, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(jwtIssuer),
		jwt.WithAudience(jwtAudience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || !token.Valid {
		return 0, "", errors.New("invalid access token")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 || claims.SessionID == "" {
		return 0, "", errors.New("invalid access token claims")
	}

	return userID, claims.SessionID, nil
}
