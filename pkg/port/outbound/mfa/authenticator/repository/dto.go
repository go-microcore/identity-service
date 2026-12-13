// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// CreateData contains the fields required to create an authenticator MFA record.
	CreateData struct {
		AccountID uint64
		Secret    string
		URL       string
		Status    domain.AccountMFAAuthenticatorStatus
	}

	// SearchData contains the filters used to query authenticator MFA records.
	SearchData struct {
		AccountID []uint64
		Secret    []string
		URL       []string
		Status    []domain.AccountMFAAuthenticatorStatus
	}

	// UpdateData contains the fields allowed to update an authenticator MFA record.
	UpdateData struct {
		Secret *string
		URL    *string
		Status *domain.AccountMFAAuthenticatorStatus
	}
)
