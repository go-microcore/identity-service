// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"context"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Accounts defines the accounts service contract.
	Accounts interface {
		// Accounts

		GetAccount(
			ctx context.Context,
			accountID uint64,
		) (*domain.Account, error)

		CreateAccount(
			ctx context.Context,
			data CreateAccountData,
		) (*domain.Account, error)

		UpdateAccount(
			ctx context.Context,
			accountID uint64,
			data UpdateAccountData,
		) error

		SearchAccounts(
			ctx context.Context,
			data SearchAccountsData,
		) (*SearchAccountsResult, error)

		DeleteAccount(
			ctx context.Context,
			accountID uint64,
		) error

		SetAccountPassword(
			ctx context.Context,
			accountID uint64,
			password string,
		) error

		NotifyAccount(
			ctx context.Context,
			accountID uint64,
			data NotifyAccountData,
		) error

		// Channels

		CreateEmailChannel(
			ctx context.Context,
			accountID uint64,
			data CreateEmailChannelData,
		) error

		UpdateEmailChannel(
			ctx context.Context,
			accountID uint64,
			data UpdateEmailChannelData,
		) error

		DeleteEmailChannel(
			ctx context.Context,
			accountID uint64,
		) error

		CreateTelegramChannel(
			ctx context.Context,
			accountID uint64,
			data CreateTelegramChannelData,
		) error

		UpdateTelegramChannel(
			ctx context.Context,
			accountID uint64,
			data UpdateTelegramChannelData,
		) error

		DeleteTelegramChannel(
			ctx context.Context,
			accountID uint64,
		) error

		// MFA

		CreateMFAAuthenticator(
			ctx context.Context,
			accountID uint64,
			data CreateMFAAuthenticatorData,
		) error

		UpdateMFAAuthenticator(
			ctx context.Context,
			accountID uint64,
			data UpdateMFAAuthenticatorData,
		) error

		DeleteMFAAuthenticator(
			ctx context.Context,
			accountID uint64,
		) error

		CreateMFAEmail(
			ctx context.Context,
			accountID uint64,
		) error

		DeleteMFAEmail(
			ctx context.Context,
			accountID uint64,
		) error

		CreateMFATelegram(
			ctx context.Context,
			accountID uint64,
		) error

		DeleteMFATelegram(
			ctx context.Context,
			accountID uint64,
		) error
	}
)
