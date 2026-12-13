// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package strategy

import (
	"context"

	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup"
)

type (
	// Strategy defines the signup strategy service contract.
	Strategy interface {
		ValidateAndNormalizeChannel(
			ctx context.Context,
			channel *signup.SignupChannel,
		) error

		GetIdempotencyKey(
			ctx context.Context,
			channel *signup.SignupChannel,
		) string

		SetNotificationDestinations(
			ctx context.Context,
			channel signup.SignupChannel,
			destinations *challengeservicev1.CreateChallengeRequest_Notification_Destinations,
		) error

		CreateChannel(
			ctx context.Context,
			accountID uint64,
			channel signup.SignupChannel,
		) error
	}
)
