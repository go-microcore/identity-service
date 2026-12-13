// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// ChannelEmail stores an email channel record for an account.
	ChannelEmail struct {
		AccountID uint64
		Address   string
		Updated   time.Time
		Created   time.Time
	}

	// ChannelTelegram stores a Telegram channel record for an account.
	ChannelTelegram struct {
		AccountID uint64
		ChatID    int64
		Updated   time.Time
		Created   time.Time
	}
)
