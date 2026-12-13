// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// MFAAuthenticator represents a mfa authenticator stored in the database.
	MFAAuthenticator struct {
		AccountID uint64    `gorm:"column:account_id"`
		Secret    string    `gorm:"column:secret"`
		URL       string    `gorm:"column:url"`
		Status    string    `gorm:"column:status"`
		Updated   time.Time `gorm:"column:updated"`
		Created   time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for MFAAuthenticator.
func (MFAAuthenticator) TableName() string {
	return "accounts_mfa_authenticator"
}
