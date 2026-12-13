// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

type (
	// CreateEmailChannelData contains the data for creating an email channel.
	CreateEmailChannelData struct {
		AccountID uint64
		Address   string
	}

	// UpdateEmailChannelData contains the data for updating an email channel.
	UpdateEmailChannelData struct {
		AccountID uint64
		Address   string
	}

	// CreateTelegramChannelData contains the data for creating a Telegram channel.
	CreateTelegramChannelData struct {
		AccountID uint64
		ChatID    int64
	}

	// UpdateTelegramChannelData contains the data for updating a Telegram channel.
	UpdateTelegramChannelData struct {
		AccountID uint64
		ChatID    int64
	}
)
