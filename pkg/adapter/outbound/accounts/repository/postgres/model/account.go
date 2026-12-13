// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/lib/pq"
	channelemail "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/email/repository/postgres/model"
	channeltelegram "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/telegram/repository/postgres/model"
	credentialpass "go.microcore.dev/identity-service/pkg/adapter/outbound/credentials/passwords/repository/postgres/model"
	mfaauthenticator "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/authenticator/repository/postgres/model"
	mfaemail "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/email/repository/postgres/model"
	mfatelegram "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/telegram/repository/postgres/model"
)

type (
	// Account represents a account stored in the database.
	Account struct {
		ID       uint64         `gorm:"column:id"`
		Username string         `gorm:"column:username"`
		Roles    pq.StringArray `gorm:"column:roles;type:text[]"`
		Status   string         `gorm:"column:status"`
		IsSystem bool           `gorm:"column:is_system"`
		Updated  time.Time      `gorm:"column:updated"`
		Created  time.Time      `gorm:"column:created"`
		// Channels
		ChannelEmail    *channelemail.ChannelEmail       `gorm:"foreignKey:AccountID;references:ID"`
		ChannelTelegram *channeltelegram.ChannelTelegram `gorm:"foreignKey:AccountID;references:ID"`
		// MFA
		MFAAuthenticator *mfaauthenticator.MFAAuthenticator `gorm:"foreignKey:AccountID;references:ID"`
		MFAEmail         *mfaemail.MFAEmail                 `gorm:"foreignKey:AccountID;references:ID"`
		MFATelegram      *mfatelegram.MFATelegram           `gorm:"foreignKey:AccountID;references:ID"`
		// Credentials
		CredentialPassword *credentialpass.CredentialPassword `gorm:"foreignKey:AccountID;references:ID"`
	}
)

// TableName returns the database table name for Account.
func (Account) TableName() string {
	return "accounts"
}
