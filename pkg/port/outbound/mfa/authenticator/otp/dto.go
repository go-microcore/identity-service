// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package otp

type (
	// GenerateResult contains OTP data for a generated authenticator secret.
	GenerateResult struct {
		Secret string
		URL    string
	}
)
