// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

import (
	"strings"
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultRoles defines the default role assigned to new accounts.
	DefaultRoles = "user"

	// DefaultCompleteNotificationTemplateID is the default completion template for signup notifications.
	DefaultCompleteNotificationTemplateID = "identity-signup-complete"

	// DefaultChannel defines the default channel used for new accounts.
	DefaultChannel = "email"

	// DefaultFormatUsername is the default username validation pattern.
	DefaultFormatUsername = "^[a-zA-Z0-9-]{3,15}$"

	// DefaultFormatPassword is the default password validation pattern.
	DefaultFormatPassword = "^[[:graph:]]{8,64}$"

	// DefaultChallengeNotificationTemplateID is the default challenge template for signup notifications.
	DefaultChallengeNotificationTemplateID = "identity-signup-challenge"
	// DefaultChallengeTTLPending is the default pending TTL for signup challenges.
	DefaultChallengeTTLPending = 30 * time.Minute
	// DefaultChallengeTTLConfirmed is the default confirmed TTL for signup challenges.
	DefaultChallengeTTLConfirmed = 30 * time.Minute
	// DefaultChallengeMaxAttemptsVerify is the default verification attempt limit for signup challenges.
	DefaultChallengeMaxAttemptsVerify = 10
	// DefaultChallengeMaxAttemptsResend is the default resend attempt limit for signup challenges.
	DefaultChallengeMaxAttemptsResend = 5
)

type (
	// Config defines the signup service configuration.
	Config struct {
		Roles                          []string
		Channel                        string
		Format                         ConfigFormat
		Challenge                      ConfigChallenge
		CompleteNotificationTemplateID string
	}

	// ConfigFormat stores the username and password validation patterns.
	ConfigFormat struct {
		Username string
		Password string
	}

	// ConfigChallenge stores the challenge template and limits for signup.
	ConfigChallenge struct {
		NotificationTemplateID string
		TTL                    ConfigChallengeTTL
		MaxAttempts            ConfigChallengeMaxAttempts
	}

	// ConfigChallengeTTL stores the pending and confirmed challenge TTLs.
	ConfigChallengeTTL struct {
		Pending   time.Duration
		Confirmed time.Duration
	}

	// ConfigChallengeMaxAttempts stores the verification and resend attempt limits.
	ConfigChallengeMaxAttempts struct {
		Verify uint32
		Resend uint32
	}
)

// NewConfig creates and validates a signup service configuration.
func NewConfig() *Config {
	return &Config{
		Roles: strings.Split(env.StrDefault("SIGNUP_ROLES", DefaultRoles), ","),
		Channel: env.StrDefault(
			"SIGNUP_CHANNEL",
			DefaultChannel,
		),
		Format: ConfigFormat{
			Username: env.StrDefault(
				"SIGNUP_FORMAT_USERNAME",
				DefaultFormatUsername,
			),
			Password: env.StrDefault(
				"SIGNUP_FORMAT_PASSWORD",
				DefaultFormatPassword,
			),
		},
		Challenge: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"SIGNUP_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"SIGNUP_CHALLENGE_TTL_PENDING",
					DefaultChallengeTTLPending,
				),
				Confirmed: env.DurDefault(
					"SIGNUP_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"SIGNUP_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"SIGNUP_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeMaxAttemptsResend,
				),
			},
		},
		CompleteNotificationTemplateID: env.StrDefault(
			"SIGNUP_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteNotificationTemplateID,
		),
	}
}
