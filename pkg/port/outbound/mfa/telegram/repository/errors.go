// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidChatID indicates the Telegram chat ID is invalid.
	ErrInvalidChatID = errors.New(
		errors.ErrValidation,
		"invalid chat id",
		"INVALID_CHAT_ID",
	)

	// ErrMFAAlreadyExists indicates a Telegram MFA record already exists.
	ErrMFAAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"mfa already exist",
		"MFA_ALREADY_EXIST",
	)

	// ErrChatIDAlreadyExists indicates the Telegram chat ID is already in use.
	ErrChatIDAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"chat id already exist",
		"CHAT_ID_ALREADY_EXIST",
	)

	// ErrMFANotFound indicates the Telegram MFA record was not found.
	ErrMFANotFound = errors.New(
		errors.ErrNotFound,
		"mfa not found",
		"MFA_NOT_FOUND",
	)

	// ErrAccountNotFound indicates the owning account was not found.
	ErrAccountNotFound = errors.New(
		errors.ErrNotFound,
		"account not found",
		"ACCOUNT_NOT_FOUND",
	)

	// ErrChatIDNotFound indicates the Telegram chat ID was not found.
	ErrChatIDNotFound = errors.New(
		errors.ErrNotFound,
		"chat id not found",
		"CHAT_ID_NOT_FOUND",
	)
)
