// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Repository defines the email mfa repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.MFAEmail, error)

		Search(
			ctx context.Context,
			data SearchData,
		) ([]domain.MFAEmail, error)

		Get(
			ctx context.Context,
			accountID uint64,
		) (*domain.MFAEmail, error)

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
