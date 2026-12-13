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
	"go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/authenticator/repository/postgres/model"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/repository"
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
) (*domain.MFAAuthenticator, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.MFAAuthenticator{
		AccountID: data.AccountID,
		Secret:    data.Secret,
		URL:       data.URL,
		Status:    string(data.Status),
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
) ([]domain.MFAAuthenticator, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by account_id
	if len(data.AccountID) > 0 {
		query = query.Where("account_id IN ?", data.AccountID)
	}

	// Search by secret
	if len(data.Secret) > 0 {
		query = query.Where("secret IN ?", data.Secret)
	}

	// Search by url
	if len(data.URL) > 0 {
		query = query.Where("url IN ?", data.URL)
	}

	// Search by status
	if len(data.Status) > 0 {
		s := make([]string, len(data.Status))
		for i, status := range data.Status {
			s[i] = string(status)
		}

		query = query.Where("status IN ?", s)
	}

	items := []model.MFAAuthenticator{}

	// Get items from database
	if err := query.
		Order("account_id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.MFAAuthenticator, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	accountID uint64,
) (*domain.MFAAuthenticator, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("account_id = ?", accountID)

	var item model.MFAAuthenticator

	// Get item from database
	if err := query.
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrMFANotFound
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

	// Update field secret
	if data.Secret != nil {
		fields["secret"] = *data.Secret
	}

	// Update field url
	if data.URL != nil {
		fields["url"] = *data.URL
	}

	// Update field status
	if data.Status != nil {
		fields["status"] = string(*data.Status)
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.MFAAuthenticator{}).
		Where("account_id = ?", accountID).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrMFANotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	accountID uint64,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.MFAAuthenticator{}, "account_id = ?", accountID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrMFANotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.MFAAuthenticator) *domain.MFAAuthenticator {
	if mod == nil {
		return nil
	}

	return &domain.MFAAuthenticator{
		AccountID: mod.AccountID,
		Secret:    mod.Secret,
		URL:       mod.URL,
		Status:    domain.AccountMFAAuthenticatorStatus(mod.Status),
		Updated:   mod.Updated,
		Created:   mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "pk_accounts_mfa_authenticator":
			return repository.ErrMFAAlreadyExists
		case "chk_accounts_mfa_authenticator_secret":
			return repository.ErrInvalidSecret
		case "chk_accounts_mfa_authenticator_url":
			return repository.ErrInvalidURL
		case "chk_accounts_mfa_authenticator_status":
			return repository.ErrInvalidStatus
		case "fk_accounts_mfa_authenticator_account_id":
			return repository.ErrAccountNotFound
		}
	}

	return nil
}
