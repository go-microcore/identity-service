// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// ChannelEmail represents a email channel stored in the database.
	ChannelEmail struct {
		AccountID uint64    `gorm:"column:account_id"`
		Address   string    `gorm:"column:address"`
		Updated   time.Time `gorm:"column:updated"`
		Created   time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for ChannelEmail.
func (ChannelEmail) TableName() string {
	return "accounts_channels_email"
}
