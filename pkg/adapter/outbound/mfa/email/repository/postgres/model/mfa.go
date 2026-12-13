// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// MFAEmail stores the email MFA address for an account.
	MFAEmail struct {
		AccountID uint64    `gorm:"column:account_id"`
		Address   string    `gorm:"column:address"`
		Updated   time.Time `gorm:"column:updated"`
		Created   time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for MFAEmail.
func (MFAEmail) TableName() string {
	return "accounts_mfa_email"
}
