// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

import (
	"context"
)

type (
	// Channels defines the channels service contract.
	Channels interface {
		// Email

		BeginCreateEmailChannel(
			ctx context.Context,
			data CreateEmailChannelData,
		) (string, error)

		CompleteCreateEmailChannel(
			ctx context.Context,
			challengeID string,
		) error

		BeginUpdateEmailChannel(
			ctx context.Context,
			data UpdateEmailChannelData,
		) (string, error)

		CompleteUpdateEmailChannel(
			ctx context.Context,
			challengeID string,
		) error

		BeginDeleteEmailChannel(
			ctx context.Context,
			accountID uint64,
		) (string, error)

		CompleteDeleteEmailChannel(
			ctx context.Context,
			challengeID string,
		) error

		// Telegram

		BeginCreateTelegramChannel(
			ctx context.Context,
			data CreateTelegramChannelData,
		) (string, error)

		CompleteCreateTelegramChannel(
			ctx context.Context,
			challengeID string,
		) error

		BeginUpdateTelegramChannel(
			ctx context.Context,
			data UpdateTelegramChannelData,
		) (string, error)

		CompleteUpdateTelegramChannel(
			ctx context.Context,
			challengeID string,
		) error

		BeginDeleteTelegramChannel(
			ctx context.Context,
			accountID uint64,
		) (string, error)

		CompleteDeleteTelegramChannel(
			ctx context.Context,
			challengeID string,
		) error
	}
)
