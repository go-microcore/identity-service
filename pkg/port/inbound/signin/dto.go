// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// SigninResultTokens contains the access and refresh tokens returned after sign-in.
	SigninResultTokens struct {
		Access  string
		Refresh string
	}

	// SigninResultMFA describes MFA requirements returned after sign-in.
	SigninResultMFA struct {
		Required bool
		Methods  []domain.AccountMFAMethod
	}

	// PasswordSigninData contains credentials and metadata for a password-based sign-in.
	PasswordSigninData struct {
		Username string
		Password string
		Device   string
		Metadata domain.AccountAuthMetadata
	}

	// EmailSigninData contains an email address and metadata for a sign-in request.
	EmailSigninData struct {
		Email    string
		Device   string
		Metadata domain.AccountAuthMetadata
	}

	// AuthenticatorMFAData contains a TOTP verification request for sign-in.
	AuthenticatorMFAData struct {
		AccountID uint64
		Device    string
		Code      string
		Metadata  domain.AccountAuthMetadata
	}

	// EmailMFAData contains an email MFA verification request for sign-in.
	EmailMFAData struct {
		AccountID uint64
		Device    string
		Metadata  domain.AccountAuthMetadata
	}

	// TelegramMFAData contains a Telegram MFA verification request for sign-in.
	TelegramMFAData struct {
		AccountID uint64
		Device    string
		Metadata  domain.AccountAuthMetadata
	}

	// SigninResult contains the sign-in response payload and MFA requirements.
	SigninResult struct {
		Tokens SigninResultTokens
		MFA    SigninResultMFA
	}
)
