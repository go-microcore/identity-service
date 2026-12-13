// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package bcrypt

import (
	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

type (
	// Config stores the bcrypt hashing configuration.
	Config struct {
		Pepper []byte
	}
)

// NewConfig creates and validates a signup service configuration.
func NewConfig() (*Config, error) {
	config := &Config{}

	papper, err := env.BytesHex("CREDENTIALS_PASSWORDS_HASHING_PAPPER")
	if err != nil {
		return nil, newConfigError(err)
	}

	config.Pepper = papper

	return config, nil
}

// newConfigError wraps a configuration error as a shutdown exit reason.
func newConfigError(err error) error {
	return shutdown.NewExitReason(
		shutdown.ExitConfigError,
		err,
	)
}
