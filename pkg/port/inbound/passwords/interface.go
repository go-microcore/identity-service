// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package passwords

import (
	"context"

	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Passwords defines the passwords service contract.
	Passwords interface {
		BeginChangePassword(
			ctx context.Context,
			accountID uint64,
			currentPassword string,
		) (string, error)

		CompleteChangePassword(
			ctx context.Context,
			challengeID string,
			newPassword string,
		) (*domain.Account, error)

		RestoreUsernamePassword(
			ctx context.Context,
			username string,
		) (*domain.Account, string, error)

		RestoreEmailPassword(
			ctx context.Context,
			email string,
		) (*domain.Account, string, error)
	}
)
