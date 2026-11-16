package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const resendEmailEndpoint = "https://api.resend.com/emails"

type ResendSender struct {
	apiKey   string
	from     string
	endpoint string
	client   *http.Client
}

func NewResendSender(apiKey, from string) (*ResendSender, error) {
	apiKey = strings.TrimSpace(apiKey)
	from = strings.TrimSpace(from)

	if apiKey == "" || from == "" {
		return nil, errors.New(
			"RESEND_API_KEY and EMAIL_FROM are required",
		)
	}

	return &ResendSender{
		apiKey:   apiKey,
		from:     from,
		endpoint: resendEmailEndpoint,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

func (s *ResendSender) SendVerificationCode(
	ctx context.Context,
	to, code string,
) error {
	if len(code) != 6 {
		return errors.New(
			"verification code must contain exactly 6 digits",
		)
	}

	for _, char := range code {
		if char < '0' || char > '9' {
			return errors.New(
				"verification code must contain only digits",
			)
		}
	}

	payload := struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
		HTML    string   `json:"html"`
	}{
		From:    s.from,
		To:      []string{to},
		Subject: "SmartChef — подтверждение email",
		Text: fmt.Sprintf(
			"Ваш код подтверждения SmartChef: %s\n"+
				"Код действителен 10 минут. "+
				"Если вы не регистрировались, проигнорируйте письмо.",
			code,
		),
		HTML: fmt.Sprintf(
			`<div style="font-family:Arial,sans-serif;
                         max-width:520px;margin:auto;padding:24px">
                <h2>Подтверждение email в SmartChef</h2>
                <p>Введите этот код на странице регистрации:</p>
                <p style="font-size:32px;font-weight:bold;
                          letter-spacing:6px">%s</p>
                <p>Код действителен 10 минут.</p>
                <p>Если вы не регистрировались в SmartChef,
                   просто проигнорируйте письмо.</p>
            </div>`,
			code,
		),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode email request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		s.endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("build email request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("send email request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"email provider returned HTTP %d",
			resp.StatusCode,
		)
	}

	var result struct {
		ID string `json:"id"`
	}

	err = json.NewDecoder(
		io.LimitReader(resp.Body, 4096),
	).Decode(&result)

	if err != nil {
		return fmt.Errorf(
			"decode email provider response: %w",
			err,
		)
	}

	if result.ID == "" {
		return errors.New(
			"email provider response has no message ID",
		)
	}

	return nil
}
