// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// MFATelegram represents a mfa telegram stored in the database.
	MFATelegram struct {
		AccountID uint64    `gorm:"column:account_id"`
		ChatID    int64     `gorm:"column:chat_id"`
		Updated   time.Time `gorm:"column:updated"`
		Created   time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for MFATelegram.
func (MFATelegram) TableName() string {
	return "accounts_mfa_telegram"
}
