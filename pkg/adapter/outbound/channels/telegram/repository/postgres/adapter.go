// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.microcore.dev/identity-service/pkg/adapter/outbound/channels/telegram/repository/postgres/model"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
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
) (*domain.ChannelTelegram, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.ChannelTelegram{
		AccountID: data.AccountID,
		ChatID:    data.ChatID,
		Updated:   now,
		Created:   now,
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
) ([]domain.ChannelTelegram, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by account_id
	if len(data.AccountID) > 0 {
		query = query.Where("account_id IN ?", data.AccountID)
	}

	// Search by chat_id
	if len(data.ChatID) > 0 {
		query = query.Where("chat_id IN ?", data.ChatID)
	}

	items := []model.ChannelTelegram{}

	// Get items from database
	if err := query.
		Order("account_id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.ChannelTelegram, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	accountID uint64,
) (*domain.ChannelTelegram, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("account_id = ?", accountID)

	var item model.ChannelTelegram

	// Get item from database
	if err := query.
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrChannelNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapObj(&item), nil
}

func (a *adapter) Update(
	ctx context.Context,
	accountID uint64,
	data repository.UpdateData,
) error {
	fields := make(map[string]any)

	// Update field chat_id
	if data.ChatID != nil {
		fields["chat_id"] = *data.ChatID
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.ChannelTelegram{}).
		Where("account_id = ?", accountID).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrChannelNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	accountID uint64,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.ChannelTelegram{}, "account_id = ?", accountID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrChannelNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.ChannelTelegram) *domain.ChannelTelegram {
	if mod == nil {
		return nil
	}

	return &domain.ChannelTelegram{
		AccountID: mod.AccountID,
		ChatID:    mod.ChatID,
		Updated:   mod.Updated,
		Created:   mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "pk_accounts_telegram_channels":
			return repository.ErrChannelAlreadyExists
		case "uq_accounts_telegram_channels_chat_id":
			return repository.ErrChatIDAlreadyExists
		case "chk_accounts_telegram_channels_chat_id":
			return repository.ErrInvalidChatID
		case "fk_accounts_telegram_channels_account_id":
			return repository.ErrAccountNotFound
		}
	}

	return nil
}
