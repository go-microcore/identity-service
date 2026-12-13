// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrChannelAlreadyExists indicates the requested channel already exists.
	ErrChannelAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"channel already exist",
		"CHANNEL_ALREADY_EXIST",
	)

	// ErrChannelNotFound indicates the requested channel does not exist.
	ErrChannelNotFound = errors.New(
		errors.ErrNotFound,
		"channel not found",
		"CHANNEL_NOT_FOUND",
	)

	// ErrLastChannel indicates the last remaining channel cannot be removed.
	ErrLastChannel = errors.New(
		errors.ErrFailedPrecondition,
		"cannot remove last channel",
		"LAST_CHANNEL",
	)

	// ErrAddressAlreadyExists indicates the email address is already linked to another channel.
	ErrAddressAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"address already exist",
		"ADDRESS_ALREADY_EXIST",
	)

	// ErrChatIDAlreadyExists indicates the Telegram chat ID is already linked to another channel.
	ErrChatIDAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"chat id already exist",
		"CHAT_ID_ALREADY_EXIST",
	)

	// ErrInvalidAction indicates an unsupported channel action was requested.
	ErrInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrInvalidChallenge indicates the channel challenge data is invalid.
	ErrInvalidChallenge = errors.New(
		errors.ErrValidation,
		"invalid challenge",
		"INVALID_CHALLENGE",
	)
)
