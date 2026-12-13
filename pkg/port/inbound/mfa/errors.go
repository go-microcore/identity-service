// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidCredentials indicates the submitted MFA credentials are invalid.
	ErrInvalidCredentials = errors.New(
		errors.ErrUnauthenticated,
		"invalid credentials",
		"INVALID_CREDENTIALS",
	)

	// ErrMFAAlreadyExists indicates the requested MFA method is already configured.
	ErrMFAAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"mfa already exists",
		"MFA_ALREADY_EXISTS",
	)

	// ErrMFANotFound indicates the requested MFA record does not exist.
	ErrMFANotFound = errors.New(
		errors.ErrNotFound,
		"mfa not found",
		"MFA_NOT_FOUND",
	)

	// ErrChannelNotFound indicates the referenced MFA channel does not exist.
	ErrChannelNotFound = errors.New(
		errors.ErrNotFound,
		"channel not found",
		"CHANNEL_NOT_FOUND",
	)

	// ErrInvalidChallenge indicates the submitted MFA challenge is invalid.
	ErrInvalidChallenge = errors.New(
		errors.ErrValidation,
		"invalid challenge",
		"INVALID_CHALLENGE",
	)
)
