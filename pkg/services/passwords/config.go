// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package passwords

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultFormatPassword is the default password validation pattern.
	DefaultFormatPassword = "^[[:graph:]]{8,64}$"

	// DefaultChangePasswordNotificationTemplateID is the default completion template for password changes.
	DefaultChangePasswordNotificationTemplateID = "identity-change-password-complete"

	// DefaultChallengeChangePasswordNotificationTemplateID is the default
	// challenge template for password changes.
	DefaultChallengeChangePasswordNotificationTemplateID = "identity-change-password-challenge"
	// DefaultChallengeChangePasswordTTLPending is the default pending TTL
	// for password change challenges.
	DefaultChallengeChangePasswordTTLPending = 10 * time.Minute
	// DefaultChallengeChangePasswordTTLConfirmed is the default confirmed TTL
	// for password change challenges.
	DefaultChallengeChangePasswordTTLConfirmed = 10 * time.Minute
	// DefaultChallengeChangePasswordMaxAttemptsVerify is the default
	// verification attempt limit for password change challenges.
	DefaultChallengeChangePasswordMaxAttemptsVerify = 10
	// DefaultChallengeChangePasswordMaxAttemptsResend is the default resend
	// attempt limit for password change challenges.
	DefaultChallengeChangePasswordMaxAttemptsResend = 5
)

type (
	// Config defines the password service configuration.
	Config struct {
		FormatPassword                       string
		ChangePasswordNotificationTemplateID string
		ChallengeChangePassword              ConfigChallenge
	}

	// ConfigChallenge stores the template and limits for a password change challenge.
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
		FormatPassword: env.StrDefault(
			"PASSWORDS_CHANGE_FORMAT",
			DefaultFormatPassword,
		),
		ChangePasswordNotificationTemplateID: env.StrDefault(
			"PASSWORDS_CHANGE_NOTIFICATION_TEMPLATE_ID",
			DefaultChangePasswordNotificationTemplateID,
		),
		ChallengeChangePassword: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"PASSWORDS_CHANGE_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeChangePasswordNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"PASSWORDS_CHANGE_CHALLENGE_TTL_PENDING",
					DefaultChallengeChangePasswordTTLPending,
				),
				Confirmed: env.DurDefault(
					"PASSWORDS_CHANGE_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeChangePasswordTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"PASSWORDS_CHANGE_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeChangePasswordMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"PASSWORDS_CHANGE_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeChangePasswordMaxAttemptsResend,
				),
			},
		},
	}
}
