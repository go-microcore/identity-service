// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidUsername indicates the supplied username is invalid.
	ErrInvalidUsername = errors.New(
		errors.ErrValidation,
		"invalid username",
		"INVALID_USERNAME",
	)

	// ErrInvalidPassword indicates the supplied password is invalid.
	ErrInvalidPassword = errors.New(
		errors.ErrValidation,
		"invalid password",
		"INVALID_PASSWORD",
	)

	// ErrUsernameAlreadyExists indicates the username is already taken.
	ErrUsernameAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"username already exists",
		"USERNAME_ALREADY_EXISTS",
	)

	// ErrInvalidChallenge indicates the submitted sign-up challenge is invalid.
	ErrInvalidChallenge = errors.New(
		errors.ErrValidation,
		"invalid challenge",
		"INVALID_CHALLENGE",
	)
)
