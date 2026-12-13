// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Repository defines the accounts repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.Account, error)

		Search(
			ctx context.Context,
			data SearchData,
		) (*SearchResult, error)

		Get(
			ctx context.Context,
			id uint64,
		) (*domain.Account, error)

		Update(
			ctx context.Context,
			id uint64,
			data UpdateData,
		) error

		Delete(
			ctx context.Context,
			id uint64,
		) error
	}
)
