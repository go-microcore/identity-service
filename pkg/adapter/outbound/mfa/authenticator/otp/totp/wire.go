//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package totp

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
	"go.microcore.dev/runtime/log"
)

func Init() (otp.Adapter, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/mfa/authenticator/otp")
}

func newAdapter(
	config *Config,
	logger *slog.Logger,
) otp.Adapter {
	return NewAdapter(
		&AdapterConfig{
			Config: config,
			Logger: logger,
		},
	)
}
