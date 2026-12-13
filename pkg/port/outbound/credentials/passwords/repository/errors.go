// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrCredentialAlreadyExists indicates the password credential already exists for the account.
	ErrCredentialAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"credential already exist",
		"CREDENTIAL_ALREADY_EXIST",
	)

	// ErrCredentialNotFound indicates the requested password credential does not exist.
	ErrCredentialNotFound = errors.New(
		errors.ErrNotFound,
		"credential not found",
		"CREDENTIAL_NOT_FOUND",
	)

	// ErrAccountNotFound indicates the referenced account does not exist.
	ErrAccountNotFound = errors.New(
		errors.ErrNotFound,
		"account not found",
		"ACCOUNT_NOT_FOUND",
	)
)
