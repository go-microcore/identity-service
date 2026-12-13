// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"context"
)

type (
	// Signin defines the signin service contract.
	Signin interface {
		PasswordSignin(
			ctx context.Context,
			data PasswordSigninData,
		) (*SigninResult, uint64, error)

		BeginEmailSignin(
			ctx context.Context,
			data EmailSigninData,
		) (string, uint64, error)

		CompleteEmailSignin(
			ctx context.Context,
			challengeID string,
		) (*SigninResult, uint64, error)

		CompleteAuthenticatorMFA(
			ctx context.Context,
			data AuthenticatorMFAData,
		) (*SigninResult, error)

		BeginEmailMFA(
			ctx context.Context,
			data EmailMFAData,
		) (string, error)

		CompleteEmailMFA(
			ctx context.Context,
			challengeID string,
		) (*SigninResult, error)

		BeginTelegramMFA(
			ctx context.Context,
			data TelegramMFAData,
		) (string, error)

		CompleteTelegramMFA(
			ctx context.Context,
			challengeID string,
		) (*SigninResult, error)
	}
)
