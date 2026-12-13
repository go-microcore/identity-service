// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package passwords

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidCredentials indicates the submitted password credentials are invalid.
	ErrInvalidCredentials = errors.New(
		errors.ErrUnauthenticated,
		"invalid credentials",
		"INVALID_CREDENTIALS",
	)

	// ErrInvalidPassword indicates the password format or value is invalid.
	ErrInvalidPassword = errors.New(
		errors.ErrValidation,
		"invalid password",
		"INVALID_PASSWORD",
	)

	// ErrInvalidChallenge indicates the submitted password challenge is invalid.
	ErrInvalidChallenge = errors.New(
		errors.ErrValidation,
		"invalid challenge",
		"INVALID_CHALLENGE",
	)
)
