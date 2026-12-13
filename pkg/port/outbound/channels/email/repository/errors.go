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

	// ErrChannelAlreadyExists indicates an email channel already exists.
	ErrChannelAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"channel already exist",
		"CHANNEL_ALREADY_EXIST",
	)

	// ErrAddressAlreadyExists indicates the email address is already in use.
	ErrAddressAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"address already exist",
		"ADDRESS_ALREADY_EXIST",
	)

	// ErrChannelNotFound indicates the email channel does not exist.
	ErrChannelNotFound = errors.New(
		errors.ErrNotFound,
		"channel not found",
		"CHANNEL_NOT_FOUND",
	)

	// ErrAccountNotFound indicates the owning account was not found.
	ErrAccountNotFound = errors.New(
		errors.ErrNotFound,
		"account not found",
		"ACCOUNT_NOT_FOUND",
	)
)
