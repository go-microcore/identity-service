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

	// ErrChannelAlreadyExists indicates a Telegram channel already exists.
	ErrChannelAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"channel already exist",
		"CHANNEL_ALREADY_EXIST",
	)

	// ErrChatIDAlreadyExists indicates the Telegram chat ID is already in use.
	ErrChatIDAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"chat id already exist",
		"CHAT_ID_ALREADY_EXIST",
	)

	// ErrChannelNotFound indicates the Telegram channel does not exist.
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
