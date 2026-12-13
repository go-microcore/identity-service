// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidAddress indicates the email address is invalid.
	ErrInvalidAddress = errors.New(
		errors.ErrValidation,
		"invalid address",
		"INVALID_ADDRESS",
	)

	// ErrMFAAlreadyExists indicates the email MFA is already configured for the account.
	ErrMFAAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"mfa already exist",
		"MFA_ALREADY_EXIST",
	)

	// ErrAddressAlreadyExists indicates the email address is already associated with another MFA record.
	ErrAddressAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"address already exist",
		"ADDRESS_ALREADY_EXIST",
	)

	// ErrMFANotFound indicates the requested email MFA record does not exist.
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

	// ErrAddressNotFound indicates the requested email address does not exist.
	ErrAddressNotFound = errors.New(
		errors.ErrNotFound,
		"address not found",
		"ADDRESS_NOT_FOUND",
	)
)
