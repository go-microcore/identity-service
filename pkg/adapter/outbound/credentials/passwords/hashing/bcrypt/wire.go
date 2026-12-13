//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package bcrypt

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	"go.microcore.dev/runtime/log"
)

func Init() (hashing.Hashing, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/credentials/passwords/hashing/bcrypt")
}

func newAdapter(
	config *Config,
	logger *slog.Logger,
) hashing.Hashing {
	return NewAdapter(
		&AdapterConfig{
			Config: config,
			Logger: logger,
		},
	)
}
