// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package totp

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	potp "github.com/pquerna/otp"
	ptotp "github.com/pquerna/otp/totp"
	"go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
)

const (
	secretSize = 20
	algorithm  = potp.AlgorithmSHA1
	period     = 30
	digits     = potp.DigitsSix
	skew       = 1
)

type (
	// AdapterConfig provides otp repository adapter configuration.
	AdapterConfig struct {
		Config *Config
		Logger *slog.Logger
	}

	adapter struct {
		*AdapterConfig
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) otp.Adapter {
	return &adapter{config}
}

func (a *adapter) Generate(
	_ context.Context,
	accountName string,
) (*otp.GenerateResult, error) {
	// Generate key
	key, err := ptotp.Generate(
		ptotp.GenerateOpts{
			Issuer:      a.Config.OTPIssuer,
			AccountName: accountName,
			Period:      period,
			SecretSize:  secretSize,
			Digits:      digits,
			Algorithm:   algorithm,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("totp gen: %w", err)
	}

	return &otp.GenerateResult{
		Secret: key.Secret(),
		URL:    key.URL(),
	}, nil
}

func (a *adapter) Validate(
	token string,
	secret string,
) error {
	valid, err := ptotp.ValidateCustom(
		token,
		secret,
		time.Now().UTC(),
		ptotp.ValidateOpts{
			Period:    period,
			Skew:      skew,
			Digits:    digits,
			Algorithm: algorithm,
		},
	)
	if err != nil {
		return otp.ErrInvalidToken
	}

	if !valid {
		return otp.ErrInvalidToken
	}

	return nil
}
