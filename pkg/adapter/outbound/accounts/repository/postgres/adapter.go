// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lib/pq"
	"go.microcore.dev/identity-service/pkg/adapter/outbound/accounts/repository/postgres/model"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/gorm"
)

type (
	// AdapterConfig provides templates repository adapter configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		PostgresManager postgres.Manager
	}

	adapter struct {
		logger          *slog.Logger
		postgresManager postgres.Manager
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:          config.Logger,
		postgresManager: config.PostgresManager,
	}
}

func (a *adapter) Create(
	ctx context.Context,
	data repository.CreateData,
) (*domain.Account, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Account{
		Username: strings.ToLower(data.Username),
		Roles:    pq.StringArray(data.Roles),
		Status:   string(data.Status),
		IsSystem: data.IsSystem,
		Updated:  now,
		Created:  now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Create(&obj)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	return mapObj(&obj), nil
}

func (a *adapter) Search(
	ctx context.Context,
	data repository.SearchData,
) (*repository.SearchResult, error) {
	// Normalize pagination
	data.Pagination.Normalize()

	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Account{})

	// Search by id
	if len(data.Filter.ID) > 0 {
		query = query.Where("id IN ?", data.Filter.ID)
	}

	// Search by username
	if len(data.Filter.Username) > 0 {
		usernames := make([]string, len(data.Filter.Username))
		for i, username := range data.Filter.Username {
			usernames[i] = strings.ToLower(username)
		}

		query = query.Where("username IN ?", usernames)
	}

	// Search by roles (exact match)
	if len(data.Filter.Roles) > 0 {
		query = query.Where("roles @> ?", pq.Array(data.Filter.Roles))
	}

	// Search by status
	if len(data.Filter.Status) > 0 {
		query = query.Where("status IN ?", data.Filter.Status)
	}

	// Search by is_system
	if data.Filter.IsSystem != nil {
		query = query.Where("is_system = ?", *data.Filter.IsSystem)
	}

	// Count matching records.
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count: %w", err)
	}

	// Define allowed sorting fields.
	sortFields := map[string]string{
		"username":  "username",
		"status":    "status",
		"is_system": "is_system",
		"created":   "created",
	}

	sortBy, ok := sortFields[data.Pagination.SortBy]
	if !ok {
		sortBy = "created"
	}

	// Determine sorting direction.
	direction := "ASC"
	if data.Pagination.Descending {
		direction = "DESC"
	}

	// Calculate offset.
	offset := (data.Pagination.Page - 1) * data.Pagination.Limit

	items := []model.Account{}

	// Get items from database.
	if err := query.
		Preload("ChannelEmail").
		Preload("ChannelTelegram").
		Preload("MFAAuthenticator").
		Preload("MFAEmail").
		Preload("MFATelegram").
		Preload("CredentialPassword").
		Order(sortBy + " " + direction).
		Order("id ASC").
		Offset(int(offset)).
		Limit(int(data.Pagination.Limit)).
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.Account, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return &repository.SearchResult{
		Items:      res,
		Page:       data.Pagination.Page,
		Limit:      data.Pagination.Limit,
		SortBy:     sortBy,
		Descending: data.Pagination.Descending,
		Total:      uint64(total),
	}, nil
}

func (a *adapter) Get(
	ctx context.Context,
	id uint64,
) (*domain.Account, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Account

	// Get item from database
	if err := query.
		Preload("ChannelEmail").
		Preload("ChannelTelegram").
		Preload("MFAAuthenticator").
		Preload("MFAEmail").
		Preload("MFATelegram").
		Preload("CredentialPassword").
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrAccountNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapObj(&item), nil
}

func (a *adapter) Update(
	ctx context.Context,
	id uint64,
	data repository.UpdateData,
) error {
	fields := make(map[string]any)

	// Update field username
	if data.Username != nil {
		fields["username"] = strings.ToLower(*data.Username)
	}

	// Update field roles
	if len(data.Roles) > 0 {
		fields["roles"] = pq.Array(data.Roles)
	}

	// Update field status
	if data.Status != nil {
		fields["status"] = string(*data.Status)
	}

	// Update field is_system
	if data.IsSystem != nil {
		fields["is_system"] = *data.IsSystem
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Account{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrAccountNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	id uint64,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Account{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrAccountNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.Account) *domain.Account {
	if mod == nil {
		return nil
	}

	// Channels

	var (
		channelEmail    *domain.AccountChannelsEmail
		channelTelegram *domain.AccountChannelsTelegram
	)

	if mod.ChannelEmail != nil {
		channelEmail = &domain.AccountChannelsEmail{
			Address: mod.ChannelEmail.Address,
		}
	}

	if mod.ChannelTelegram != nil {
		channelTelegram = &domain.AccountChannelsTelegram{
			ChatID: mod.ChannelTelegram.ChatID,
		}
	}

	// MFA

	var (
		mfaAuthenticator *domain.AccountMFAAuthenticator
		mfaEmail         *domain.AccountMFAEmail
		mfaTelegram      *domain.AccountMFATelegram
	)

	if mod.MFAAuthenticator != nil {
		mfaAuthenticator = &domain.AccountMFAAuthenticator{
			Secret: mod.MFAAuthenticator.Secret,
			URL:    mod.MFAAuthenticator.URL,
			Status: domain.AccountMFAAuthenticatorStatus(mod.MFAAuthenticator.Status),
		}
	}

	if mod.MFAEmail != nil {
		mfaEmail = &domain.AccountMFAEmail{
			Address: mod.MFAEmail.Address,
		}
	}

	if mod.MFATelegram != nil {
		mfaTelegram = &domain.AccountMFATelegram{
			ChatID: mod.MFATelegram.ChatID,
		}
	}

	// Credentials

	var credentialPassword *domain.AccountCredentialPassword

	if mod.CredentialPassword != nil {
		credentialPassword = &domain.AccountCredentialPassword{
			Hash:           mod.CredentialPassword.Hash,
			ChangeRequired: mod.CredentialPassword.ChangeRequired,
		}
	}

	return &domain.Account{
		ID:       mod.ID,
		Username: mod.Username,
		Roles:    []string(mod.Roles),
		Status:   domain.AccountStatus(mod.Status),
		IsSystem: mod.IsSystem,
		Channels: domain.AccountChannels{
			Email:    channelEmail,
			Telegram: channelTelegram,
		},
		MFA: domain.AccountMFA{
			Authenticator: mfaAuthenticator,
			Email:         mfaEmail,
			Telegram:      mfaTelegram,
		},
		Credentials: domain.AccountCredentials{
			Password: credentialPassword,
		},
		Updated: mod.Updated,
		Created: mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "uq_accounts_username":
			return repository.ErrUsernameAlreadyExists
		case "chk_accounts_username":
			return repository.ErrInvalidUsername
		case "chk_accounts_roles":
			return repository.ErrInvalidRoles
		case "chk_accounts_status":
			return repository.ErrInvalidStatus
		}
	}

	return nil
}
