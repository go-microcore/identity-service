// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// CredentialPassword stores the password hash and metadata for an account.
	CredentialPassword struct {
		AccountID      uint64    `gorm:"column:account_id"`
		Hash           []byte    `gorm:"column:hash"`
		ChangeRequired bool      `gorm:"column:change_required"`
		Updated        time.Time `gorm:"column:updated"`
		Created        time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for CredentialPassword.
func (CredentialPassword) TableName() string {
	return "accounts_credentials_password"
}
