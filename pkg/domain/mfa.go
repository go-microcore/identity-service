// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// MFAAuthenticator stores authenticator MFA metadata for an account.
	MFAAuthenticator struct {
		AccountID uint64
		Secret    string
		URL       string
		Status    AccountMFAAuthenticatorStatus
		Updated   time.Time
		Created   time.Time
	}

	// MFAEmail stores email MFA metadata for an account.
	MFAEmail struct {
		AccountID uint64
		Address   string
		Updated   time.Time
		Created   time.Time
	}

	// MFATelegram stores Telegram MFA metadata for an account.
	MFATelegram struct {
		AccountID uint64
		ChatID    int64
		Updated   time.Time
		Created   time.Time
	}
)
