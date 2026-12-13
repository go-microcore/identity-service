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
	"go.microcore.dev/identity-service/pkg/adapter/outbound/credentials/passwords/repository/postgres/model"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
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
) (*domain.CredentialPassword, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.CredentialPassword{
		AccountID:      data.AccountID,
		Hash:           data.Hash,
		ChangeRequired: data.ChangeRequired,
		Updated:        now,
		Created:        now,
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
) ([]domain.CredentialPassword, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by account_id
	if len(data.AccountID) > 0 {
		query = query.Where("account_id IN ?", data.AccountID)
	}

	items := []model.CredentialPassword{}

	// Get items from database
	if err := query.
		Order("account_id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.CredentialPassword, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	accountID uint64,
) (*domain.CredentialPassword, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("account_id = ?", accountID)

	var item model.CredentialPassword

	// Get item from database
	if err := query.
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrCredentialNotFound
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

	// Update field hash
	if len(data.Hash) > 0 {
		fields["hash"] = data.Hash
	}

	// Update field change_required
	if data.ChangeRequired != nil {
		fields["change_required"] = *data.ChangeRequired
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.CredentialPassword{}).
		Where("account_id = ?", accountID).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrCredentialNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	accountID uint64,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.CredentialPassword{}, "account_id = ?", accountID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrCredentialNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.CredentialPassword) *domain.CredentialPassword {
	if mod == nil {
		return nil
	}

	return &domain.CredentialPassword{
		AccountID:      mod.AccountID,
		Hash:           mod.Hash,
		ChangeRequired: mod.ChangeRequired,
		Updated:        mod.Updated,
		Created:        mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "pk_accounts_credentials_password":
			return repository.ErrCredentialAlreadyExists
		case "fk_accounts_credentials_password_account_id":
			return repository.ErrAccountNotFound
		}
	}

	return nil
}
