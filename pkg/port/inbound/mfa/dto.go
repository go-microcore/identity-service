// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

type (
	// BeginCreateAuthenticatorResult contains the secret and provisioning URL for an authenticator MFA setup.
	BeginCreateAuthenticatorResult struct {
		Secret string
		URL    string
	}
)
