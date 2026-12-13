// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrUsernameAlreadyExists indicates the supplied username is already taken.
	ErrUsernameAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"username already exist",
		"USERNAME_ALREADY_EXIST",
	)

	// ErrInvalidUsername indicates the username format is invalid.
	ErrInvalidUsername = errors.New(
		errors.ErrValidation,
		"invalid username",
		"INVALID_USERNAME",
	)

	// ErrInvalidRoles indicates the supplied roles are invalid.
	ErrInvalidRoles = errors.New(
		errors.ErrValidation,
		"invalid roles",
		"INVALID_ROLES",
	)

	// ErrInvalidStatus indicates the supplied account status is invalid.
	ErrInvalidStatus = errors.New(
		errors.ErrValidation,
		"invalid status",
		"INVALID_STATUS",
	)

	// ErrAccountNotFound indicates the requested account does not exist.
	ErrAccountNotFound = errors.New(
		errors.ErrNotFound,
		"account not found",
		"ACCOUNT_NOT_FOUND",
	)
)
