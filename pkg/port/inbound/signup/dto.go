// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

type (
	// SignupChannel contains the selected sign-up delivery channel.
	SignupChannel struct {
		Email *SignupChannelEmail
	}

	// SignupChannelEmail stores the email address selected for sign-up.
	SignupChannelEmail struct {
		Address string
	}

	// BeginSignupData contains the data required to start a sign-up challenge.
	BeginSignupData struct {
		Username string
		Password string
		Channel  SignupChannel
	}
)
