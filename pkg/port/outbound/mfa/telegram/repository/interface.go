// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Repository defines the telegram mfa repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.MFATelegram, error)

		Search(
			ctx context.Context,
			data SearchData,
		) ([]domain.MFATelegram, error)

		Get(
			ctx context.Context,
			accountID uint64,
		) (*domain.MFATelegram, error)

		Update(
			ctx context.Context,
			accountID uint64,
			data UpdateData,
		) error

		Delete(
			ctx context.Context,
			accountID uint64,
		) error
	}
)
