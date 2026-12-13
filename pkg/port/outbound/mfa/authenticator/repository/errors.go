// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidSecret indicates the authenticator secret is invalid.
	ErrInvalidSecret = errors.New(
		errors.ErrValidation,
		"invalid secret",
		"INVALID_SECRET",
	)

	// ErrInvalidURL indicates the authenticator url is invalid.
	ErrInvalidURL = errors.New(
		errors.ErrValidation,
		"invalid url",
		"INVALID_URL",
	)

	// ErrInvalidStatus indicates the authenticator MFA status is invalid.
	ErrInvalidStatus = errors.New(
		errors.ErrValidation,
		"invalid status",
		"INVALID_STATUS",
	)

	// ErrMFAAlreadyExists indicates the authenticator MFA is already configured for the account.
	ErrMFAAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"mfa already exist",
		"MFA_ALREADY_EXIST",
	)

	// ErrMFANotFound indicates the requested authenticator MFA record does not exist.
	ErrMFANotFound = errors.New(
		errors.ErrNotFound,
		"mfa not found",
		"MFA_NOT_FOUND",
	)

	// ErrAccountNotFound indicates the referenced account does not exist.
	ErrAccountNotFound = errors.New(
		errors.ErrNotFound,
		"account not found",
		"ACCOUNT_NOT_FOUND",
	)
)
