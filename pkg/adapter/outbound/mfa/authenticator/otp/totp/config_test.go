// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package totp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	otp "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/authenticator/otp/totp"
)

func TestNewConfig(t *testing.T) {
	t.Setenv("OTP_ISSUER", "test")

	cfg := otp.NewConfig()

	require.Equal(t, "test", cfg.OTPIssuer)
}

//nolint:paralleltest // uses environment variables
func TestNewConfig_Default(t *testing.T) {
	cfg := otp.NewConfig()

	require.Equal(t, otp.DefaultOTPIssuer, cfg.OTPIssuer)
}
