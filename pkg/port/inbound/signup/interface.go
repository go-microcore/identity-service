// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

import (
	"context"
)

type (
	// Signup defines the signup service contract.
	Signup interface {
		BeginSignup(
			ctx context.Context,
			data BeginSignupData,
		) (string, error)

		CompleteSignup(
			ctx context.Context,
			challengeID string,
		) error
	}
)
