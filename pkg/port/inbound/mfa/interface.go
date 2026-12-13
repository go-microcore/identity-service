// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

import (
	"context"
)

type (
	// MFA defines the mfa service contract.
	MFA interface {
		// Authenticator

		BeginCreateAuthenticator(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
		) (*BeginCreateAuthenticatorResult, error)

		CompleteCreateAuthenticator(
			ctx context.Context,
			accountID uint64,
			code string,
		) error

		DeleteAuthenticator(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
			code string,
		) error

		// Email

		BeginCreateEmail(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
		) (string, error)

		CompleteCreateEmail(
			ctx context.Context,
			challengeID string,
		) error

		BeginDeleteEmail(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
		) (string, error)

		CompleteDeleteEmail(
			ctx context.Context,
			challengeID string,
		) error

		// Telegram

		BeginCreateTelegram(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
		) (string, error)

		CompleteCreateTelegram(
			ctx context.Context,
			challengeID string,
		) error

		BeginDeleteTelegram(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
		) (string, error)

		CompleteDeleteTelegram(
			ctx context.Context,
			challengeID string,
		) error
	}
)
