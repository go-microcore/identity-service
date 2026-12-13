// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package totp

import (
	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultOTPIssuer specifies the default service name displayed in authenticator apps.
	DefaultOTPIssuer = "Microcore"
)

type (
	// Config defines the OTP service configuration.
	Config struct {
		OTPIssuer string
	}
)

// NewConfig creates and validates a OTP service configuration.
func NewConfig() *Config {
	return &Config{
		OTPIssuer: env.StrDefault("OTP_ISSUER", DefaultOTPIssuer),
	}
}
