// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package otp

import (
	"context"
)

type (
	// Adapter defines the interface for the otp repository adapter.
	Adapter interface {
		Generate(
			ctx context.Context,
			accountName string,
		) (*GenerateResult, error)

		Validate(
			token string,
			secret string,
		) error
	}
)
