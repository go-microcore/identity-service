// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package notifications

import (
	"context"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Notifications defines the account notifications contract.
	Notifications interface {
		Send(
			ctx context.Context,
			account *domain.Account,
			data SendData,
		) error
	}
)
