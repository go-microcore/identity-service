// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package bcrypt

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	"golang.org/x/crypto/bcrypt"
)

type (
	// AdapterConfig provides accounts passwords adapter configuration.
	AdapterConfig struct {
		Config *Config
		Logger *slog.Logger
	}

	adapter struct {
		config *Config
		logger *slog.Logger
	}
)

const (
	hashCost = 14
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) hashing.Hashing {
	return &adapter{
		config: config.Config,
		logger: config.Logger,
	}
}

func (a *adapter) GenerateHash(
	ctx context.Context,
	password []byte,
) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword(
		append(password, a.config.Pepper...),
		hashCost,
	)
	if err != nil {
		return nil, fmt.Errorf("generate from password: %w", err)
	}

	return hash, nil
}

func (a *adapter) Compare(
	ctx context.Context,
	hash []byte,
	password []byte,
) error {
	if err := bcrypt.CompareHashAndPassword(
		hash,
		append(password, a.config.Pepper...),
	); err != nil {
		return fmt.Errorf("compare hash and password: %w", err)
	}

	return nil
}
