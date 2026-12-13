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
	"go.microcore.dev/identity-service/pkg/adapter/outbound/channels/email/repository/postgres/model"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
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
) (*domain.ChannelEmail, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.ChannelEmail{
		AccountID: data.AccountID,
		Address:   strings.ToLower(data.Address),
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
) ([]domain.ChannelEmail, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by account_id
	if len(data.AccountID) > 0 {
		query = query.Where("account_id IN ?", data.AccountID)
	}

	// Search by address
	if len(data.Address) > 0 {
		addresses := make([]string, len(data.Address))
		for i, username := range data.Address {
			addresses[i] = strings.ToLower(username)
		}

		query = query.Where("address IN ?", addresses)
	}

	items := []model.ChannelEmail{}

	// Get items from database
	if err := query.
		Order("account_id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.ChannelEmail, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	accountID uint64,
) (*domain.ChannelEmail, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("account_id = ?", accountID)

	var item model.ChannelEmail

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

	// Update field address
	if data.Address != nil {
		fields["address"] = strings.ToLower(*data.Address)
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.ChannelEmail{}).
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
		Delete(&model.ChannelEmail{}, "account_id = ?", accountID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrChannelNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.ChannelEmail) *domain.ChannelEmail {
	if mod == nil {
		return nil
	}

	return &domain.ChannelEmail{
		AccountID: mod.AccountID,
		Address:   mod.Address,
		Updated:   mod.Updated,
		Created:   mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "pk_accounts_email_channels":
			return repository.ErrChannelAlreadyExists
		case "uq_accounts_email_channels_address":
			return repository.ErrAddressAlreadyExists
		case "chk_accounts_email_channels_address":
			return repository.ErrInvalidAddress
		case "fk_accounts_email_channels_account_id":
			return repository.ErrAccountNotFound
		}
	}

	return nil
}
