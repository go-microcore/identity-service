// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidCredentials indicates the submitted credentials are invalid.
	ErrInvalidCredentials = errors.New(
		errors.ErrUnauthenticated,
		"invalid credentials",
		"INVALID_CREDENTIALS",
	)

	// ErrPasswordChangeRequired indicates the account requires a password change before continuing.
	ErrPasswordChangeRequired = errors.New(
		errors.ErrFailedPrecondition,
		"password change required",
		"PASSWORD_CHANGE_REQUIRED",
	)

	// ErrAccountInactive indicates the account is not active.
	ErrAccountInactive = errors.New(
		errors.ErrFailedPrecondition,
		"account inactive",
		"ACCOUNT_INACTIVE",
	)

	// ErrSigninMethodIncompatible indicates the sign-in method does not match the configured MFA setup.
	ErrSigninMethodIncompatible = errors.New(
		errors.ErrFailedPrecondition,
		"signin method is incompatible with multi-factor authentication configuration",
		"SIGNIN_METHOD_INCOMPATIBLE",
	)

	// ErrChannelNotFound indicates the referenced channel does not exist.
	ErrChannelNotFound = errors.New(
		errors.ErrNotFound,
		"channel not found",
		"CHANNEL_NOT_FOUND",
	)

	// ErrInvalidChallenge indicates the submitted challenge is invalid.
	ErrInvalidChallenge = errors.New(
		errors.ErrValidation,
		"invalid challenge",
		"INVALID_CHALLENGE",
	)
)
