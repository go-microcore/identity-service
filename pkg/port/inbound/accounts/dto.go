// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"time"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Data

	// AccountChannels contains the enabled account communication channels.
	AccountChannels struct {
		Email    *AccountChannelsEmail
		Telegram *AccountChannelsTelegram
	}

	// AccountChannelsEmail stores an email channel for an account.
	AccountChannelsEmail struct {
		Address string
	}

	// AccountChannelsTelegram stores a Telegram channel for an account.
	AccountChannelsTelegram struct {
		ChatID int64
	}

	// CreateAccountData contains the fields required to create an account.
	CreateAccountData struct {
		Username string
		Password string
		Roles    []string
		Status   domain.AccountStatus
		IsSystem bool
		Channels AccountChannels
	}

	// UpdateAccountData contains the fields allowed to update an account.
	UpdateAccountData struct {
		Username *string
		Roles    []string
		Status   *domain.AccountStatus
		IsSystem *bool
	}

	// SearchAccountsData defines the filters and pagination options used to search for accounts.
	SearchAccountsData struct {
		Filter     SearchAccountsFilterData
		Pagination SearchAccountsPaginationData
	}

	// SearchAccountsFilterData defines the filters used to narrow down accounts search results.
	SearchAccountsFilterData struct {
		ID       []uint64
		Username []string
		Roles    []string
		Status   []domain.AccountStatus
		IsSystem *bool
	}

	// SearchAccountsPaginationData defines the pagination and sorting options for accounts search results.
	SearchAccountsPaginationData struct {
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
	}

	// NotifyAccountData contains the notification payload for an account event.
	NotifyAccountData struct {
		TemplateID string
		Variables  map[string]any
		Scheduled  time.Time
	}

	// CreateEmailChannelData contains the data needed to create an email channel.
	CreateEmailChannelData struct {
		Address string
	}

	// UpdateEmailChannelData contains the data needed to update an email channel.
	UpdateEmailChannelData struct {
		Address *string
	}

	// CreateTelegramChannelData contains the data needed to create a Telegram channel.
	CreateTelegramChannelData struct {
		ChatID int64
	}

	// UpdateTelegramChannelData contains the data needed to update a Telegram channel.
	UpdateTelegramChannelData struct {
		ChatID *int64
	}

	// CreateMFAAuthenticatorData contains the data needed to create authenticator MFA.
	CreateMFAAuthenticatorData struct {
		Secret string
		Status domain.AccountMFAAuthenticatorStatus
	}

	// UpdateMFAAuthenticatorData contains the data needed to update authenticator MFA.
	UpdateMFAAuthenticatorData struct {
		Secret *string
		Status *domain.AccountMFAAuthenticatorStatus
	}

	// Results

	// SearchAccountsResult contains the accounts returned by a search query.
	SearchAccountsResult struct {
		Items      []domain.Account
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
		Total      uint64
	}
)
