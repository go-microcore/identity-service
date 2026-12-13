// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthenticatorrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/repository"
	mfaemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/email/repository"
	mfatelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/telegram/repository"
)

type (
	// ServiceConfig provides accounts service configuration.
	ServiceConfig struct {
		Logger                        *slog.Logger
		AccountsRepository            accountsrepo.Repository
		AccountsNotifications         accountsnotify.Notifications
		CredentialPasswordsHashing    credpasshashing.Hashing
		CredentialPasswordsRepository credpassrepo.Repository
		ChannelsEmailRepository       channelsemailrepo.Repository
		ChannelsTelegramRepository    channelstelegramrepo.Repository
		MFAAuthenticatorRepository    mfaauthenticatorrepo.Repository
		MFAEmailRepository            mfaemailrepo.Repository
		MFATelegramRepository         mfatelegramrepo.Repository
	}

	service struct {
		logger                        *slog.Logger
		accountsRepository            accountsrepo.Repository
		accountsNotifications         accountsnotify.Notifications
		credentialPasswordsHashing    credpasshashing.Hashing
		credentialPasswordsRepository credpassrepo.Repository
		channelsEmailRepository       channelsemailrepo.Repository
		channelsTelegramRepository    channelstelegramrepo.Repository
		mfaAuthenticatorRepository    mfaauthenticatorrepo.Repository
		mfaEmailRepository            mfaemailrepo.Repository
		mfaTelegramRepository         mfatelegramrepo.Repository
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) accounts.Accounts {
	return &service{
		logger:                        config.Logger,
		accountsRepository:            config.AccountsRepository,
		accountsNotifications:         config.AccountsNotifications,
		credentialPasswordsHashing:    config.CredentialPasswordsHashing,
		credentialPasswordsRepository: config.CredentialPasswordsRepository,
		channelsEmailRepository:       config.ChannelsEmailRepository,
		channelsTelegramRepository:    config.ChannelsTelegramRepository,
		mfaAuthenticatorRepository:    config.MFAAuthenticatorRepository,
		mfaEmailRepository:            config.MFAEmailRepository,
		mfaTelegramRepository:         config.MFATelegramRepository,
	}
}

// GetAccount returns the account data for the provided account ID.
func (s *service) GetAccount(
	ctx context.Context,
	accountID uint64,
) (*domain.Account, error) {
	// Get account
	item, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	return item, nil
}

// CreateAccount creates a new account and initializes related credentials and channels.
func (s *service) CreateAccount(
	ctx context.Context,
	data accounts.CreateAccountData,
) (*domain.Account, error) {
	// Generate password hash
	passwordHash, err := s.credentialPasswordsHashing.GenerateHash(
		ctx,
		[]byte(data.Password),
	)
	if err != nil {
		return nil, fmt.Errorf("generate password hash: %w", err)
	}

	// Create account
	account, err := s.accountsRepository.Create(
		ctx,
		accountsrepo.CreateData{
			Username: data.Username,
			Roles:    data.Roles,
			Status:   data.Status,
			IsSystem: data.IsSystem,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}

	// Create password credential
	if _, err := s.credentialPasswordsRepository.Create(
		ctx,
		credpassrepo.CreateData{
			AccountID:      account.ID,
			Hash:           passwordHash,
			ChangeRequired: false,
		},
	); err != nil {
		return nil, fmt.Errorf("create password credential: %w", err)
	}

	// Create email channel
	if data.Channels.Email != nil {
		if _, err := s.channelsEmailRepository.Create(
			ctx,
			channelsemailrepo.CreateData{
				AccountID: account.ID,
				Address:   data.Channels.Email.Address,
			},
		); err != nil {
			return nil, fmt.Errorf("create email channel: %w", err)
		}
	}

	// Create telegram channel
	if data.Channels.Telegram != nil {
		if _, err := s.channelsTelegramRepository.Create(
			ctx,
			channelstelegramrepo.CreateData{
				AccountID: account.ID,
				ChatID:    data.Channels.Telegram.ChatID,
			},
		); err != nil {
			return nil, fmt.Errorf("create telegram channel: %w", err)
		}
	}

	return account, nil
}

// UpdateAccount updates account metadata for the given account ID.
func (s *service) UpdateAccount(
	ctx context.Context,
	accountID uint64,
	data accounts.UpdateAccountData,
) error {
	// Update account
	if err := s.accountsRepository.Update(
		ctx,
		accountID,
		accountsrepo.UpdateData{
			Username: data.Username,
			Roles:    data.Roles,
			Status:   data.Status,
			IsSystem: data.IsSystem,
		},
	); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	return nil
}

// SearchAccounts returns accounts matching the provided filters.
func (s *service) SearchAccounts(
	ctx context.Context,
	data accounts.SearchAccountsData,
) (*accounts.SearchAccountsResult, error) {
	// Search accounts
	res, err := s.accountsRepository.Search(
		ctx,
		accountsrepo.SearchData{
			Filter:     accountsrepo.SearchFilterData(data.Filter),
			Pagination: accountsrepo.SearchPaginationData(data.Pagination),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	return &accounts.SearchAccountsResult{
		Items:      res.Items,
		Page:       res.Page,
		Limit:      res.Limit,
		SortBy:     res.SortBy,
		Descending: res.Descending,
		Total:      res.Total,
	}, nil
}

// DeleteAccount removes the account by ID.
func (s *service) DeleteAccount(
	ctx context.Context,
	accountID uint64,
) error {
	// Delete account
	if err := s.accountsRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}

// SetAccountPassword updates the password for the specified account.
func (s *service) SetAccountPassword(
	ctx context.Context,
	accountID uint64,
	password string,
) error {
	// Generate password hash
	passwordHash, err := s.credentialPasswordsHashing.GenerateHash(
		ctx,
		[]byte(password),
	)
	if err != nil {
		return fmt.Errorf("generate password hash: %w", err)
	}

	// Update password credential
	if err := s.credentialPasswordsRepository.Update(
		ctx,
		accountID,
		credpassrepo.UpdateData{
			Hash:           passwordHash,
			ChangeRequired: nil,
		},
	); err != nil {
		return fmt.Errorf("update password credential: %w", err)
	}

	return nil
}

// NotifyAccount sends a notification to the account using the provided template data.
func (s *service) NotifyAccount(
	ctx context.Context,
	accountID uint64,
	data accounts.NotifyAccountData,
) error {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}

	// Send notifications
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: data.TemplateID,
			Variables:  data.Variables,
			Scheduled:  data.Scheduled,
		},
	); err != nil {
		return fmt.Errorf("send notifications: %w", err)
	}

	return nil
}

// CreateEmailChannel creates an email channel for the account.
func (s *service) CreateEmailChannel(
	ctx context.Context,
	accountID uint64,
	data accounts.CreateEmailChannelData,
) error {
	// Create channel
	if _, err := s.channelsEmailRepository.Create(
		ctx,
		channelsemailrepo.CreateData{
			AccountID: accountID,
			Address:   data.Address,
		},
	); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// UpdateEmailChannel updates the email channel for the account.
func (s *service) UpdateEmailChannel(
	ctx context.Context,
	accountID uint64,
	data accounts.UpdateEmailChannelData,
) error {
	// Update channel
	if err := s.channelsEmailRepository.Update(
		ctx,
		accountID,
		channelsemailrepo.UpdateData{
			Address: data.Address,
		},
	); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	return nil
}

// DeleteEmailChannel deletes the email channel from the account.
func (s *service) DeleteEmailChannel(
	ctx context.Context,
	accountID uint64,
) error {
	// Delete channel
	if err := s.channelsEmailRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}

// CreateTelegramChannel creates a Telegram channel for the account.
func (s *service) CreateTelegramChannel(
	ctx context.Context,
	accountID uint64,
	data accounts.CreateTelegramChannelData,
) error {
	// Create channel
	if _, err := s.channelsTelegramRepository.Create(
		ctx,
		channelstelegramrepo.CreateData{
			AccountID: accountID,
			ChatID:    data.ChatID,
		},
	); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// UpdateTelegramChannel updates the Telegram channel for the account.
func (s *service) UpdateTelegramChannel(
	ctx context.Context,
	accountID uint64,
	data accounts.UpdateTelegramChannelData,
) error {
	// Update channel
	if err := s.channelsTelegramRepository.Update(
		ctx,
		accountID,
		channelstelegramrepo.UpdateData{
			ChatID: data.ChatID,
		},
	); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	return nil
}

// DeleteTelegramChannel deletes the Telegram channel from the account.
func (s *service) DeleteTelegramChannel(
	ctx context.Context,
	accountID uint64,
) error {
	// Delete channel
	if err := s.channelsTelegramRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}

// CreateMFAAuthenticator creates an authenticator MFA record for the account.
func (s *service) CreateMFAAuthenticator(
	ctx context.Context,
	accountID uint64,
	data accounts.CreateMFAAuthenticatorData,
) error {
	// Create mfa
	if _, err := s.mfaAuthenticatorRepository.Create(
		ctx,
		mfaauthenticatorrepo.CreateData{
			AccountID: accountID,
			Secret:    data.Secret,
			Status:    data.Status,
		},
	); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// UpdateMFAAuthenticator updates the authenticator MFA metadata for the account.
func (s *service) UpdateMFAAuthenticator(
	ctx context.Context,
	accountID uint64,
	data accounts.UpdateMFAAuthenticatorData,
) error {
	// Update mfa
	if err := s.mfaAuthenticatorRepository.Update(
		ctx,
		accountID,
		mfaauthenticatorrepo.UpdateData{
			Secret: data.Secret,
			Status: data.Status,
		},
	); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	return nil
}

// DeleteMFAAuthenticator deletes the authenticator MFA from the account.
func (s *service) DeleteMFAAuthenticator(
	ctx context.Context,
	accountID uint64,
) error {
	// Delete mfa
	if err := s.mfaAuthenticatorRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}

// CreateMFAEmail creates an email MFA entry for the account.
func (s *service) CreateMFAEmail(
	ctx context.Context,
	accountID uint64,
) error {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account.Channels.Email == nil {
		return accounts.ErrChannelNotFound
	}

	// Create mfa
	if _, err := s.mfaEmailRepository.Create(
		ctx,
		mfaemailrepo.CreateData{
			AccountID: accountID,
			Address:   account.Channels.Email.Address,
		},
	); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// DeleteMFAEmail deletes the email MFA from the account.
func (s *service) DeleteMFAEmail(
	ctx context.Context,
	accountID uint64,
) error {
	// Delete mfa
	if err := s.mfaEmailRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}

// CreateMFATelegram creates a Telegram MFA entry for the account.
func (s *service) CreateMFATelegram(
	ctx context.Context,
	accountID uint64,
) error {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account.Channels.Telegram == nil {
		return accounts.ErrChannelNotFound
	}

	// Create mfa
	if _, err := s.mfaTelegramRepository.Create(
		ctx,
		mfatelegramrepo.CreateData{
			AccountID: accountID,
			ChatID:    account.Channels.Telegram.ChatID,
		},
	); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// DeleteMFATelegram deletes the Telegram MFA from the account.
func (s *service) DeleteMFATelegram(
	ctx context.Context,
	accountID uint64,
) error {
	// Delete mfa
	if err := s.mfaTelegramRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}
