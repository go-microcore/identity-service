// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// ChannelTelegram represents a telegram channel stored in the database.
	ChannelTelegram struct {
		AccountID uint64    `gorm:"column:account_id"`
		ChatID    int64     `gorm:"column:chat_id"`
		Updated   time.Time `gorm:"column:updated"`
		Created   time.Time `gorm:"column:created"`
	}
)

// TableName returns the Telegram channel table name.
func (ChannelTelegram) TableName() string {
	return "accounts_channels_telegram"
}
