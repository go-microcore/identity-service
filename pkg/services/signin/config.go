// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultVerificationNotificationTemplateID is the default verification notification template ID.
	DefaultVerificationNotificationTemplateID = "identity-signin-verification"
	// DefaultCompleteNotificationTemplateID is the default completion notification template ID.
	DefaultCompleteNotificationTemplateID = "identity-signin-complete"

	// DefaultChallengeSigninEmailNotificationTemplateID is the default email sign-in challenge template ID.
	DefaultChallengeSigninEmailNotificationTemplateID = "identity-signin-email-challenge"
	// DefaultChallengeSigninEmailTTLPending is the default pending TTL for email sign-in challenges.
	DefaultChallengeSigninEmailTTLPending = 10 * time.Minute
	// DefaultChallengeSigninEmailTTLConfirmed is the default confirmed TTL for email sign-in challenges.
	DefaultChallengeSigninEmailTTLConfirmed = 10 * time.Minute
	// DefaultChallengeSigninEmailMaxAttemptsVerify is the default verify-attempt limit for email sign-in challenges.
	DefaultChallengeSigninEmailMaxAttemptsVerify = 10
	// DefaultChallengeSigninEmailMaxAttemptsResend is the default resend-attempt limit for email sign-in challenges.
	DefaultChallengeSigninEmailMaxAttemptsResend = 5

	// DefaultChallengeEmailMFANotificationTemplateID is the default email MFA challenge template ID.
	DefaultChallengeEmailMFANotificationTemplateID = "identity-signin-mfa-email-challenge"
	// DefaultChallengeEmailMFATTLPending is the default pending TTL for email MFA challenges.
	DefaultChallengeEmailMFATTLPending = 10 * time.Minute
	// DefaultChallengeEmailMFATTLConfirmed is the default confirmed TTL for email MFA challenges.
	DefaultChallengeEmailMFATTLConfirmed = 10 * time.Minute
	// DefaultChallengeEmailMFAMaxAttemptsVerify is the default verify-attempt limit for email MFA challenges.
	DefaultChallengeEmailMFAMaxAttemptsVerify = 10
	// DefaultChallengeEmailMFAMaxAttemptsResend is the default resend-attempt limit for email MFA challenges.
	DefaultChallengeEmailMFAMaxAttemptsResend = 5

	// DefaultChallengeTelegramMFANotificationTemplateID is the default Telegram MFA challenge template ID.
	DefaultChallengeTelegramMFANotificationTemplateID = "identity-signin-mfa-telegram-challenge"
	// DefaultChallengeTelegramMFATTLPending is the default pending TTL for Telegram MFA challenges.
	DefaultChallengeTelegramMFATTLPending = 10 * time.Minute
	// DefaultChallengeTelegramMFATTLConfirmed is the default confirmed TTL for Telegram MFA challenges.
	DefaultChallengeTelegramMFATTLConfirmed = 10 * time.Minute
	// DefaultChallengeTelegramMFAMaxAttemptsVerify is the default verify-attempt limit for Telegram MFA challenges.
	DefaultChallengeTelegramMFAMaxAttemptsVerify = 10
	// DefaultChallengeTelegramMFAMaxAttemptsResend is the default resend-attempt limit for Telegram MFA challenges.
	DefaultChallengeTelegramMFAMaxAttemptsResend = 5
)

type (
	// Config defines the sign-in service configuration.
	Config struct {
		VerificationNotificationTemplateID string
		CompleteNotificationTemplateID     string
		// Challenges contains sign-in challenge settings.
		ChallengeSigninEmail ConfigChallenge
		ChallengeEmailMFA    ConfigChallenge
		ChallengeTelegramMFA ConfigChallenge
	}

	// ConfigChallenge defines the challenge settings for a sign-in flow.
	ConfigChallenge struct {
		NotificationTemplateID string
		TTL                    ConfigChallengeTTL
		MaxAttempts            ConfigChallengeMaxAttempts
	}

	// ConfigChallengeTTL defines the TTL values for a sign-in challenge.
	ConfigChallengeTTL struct {
		Pending   time.Duration
		Confirmed time.Duration
	}

	// ConfigChallengeMaxAttempts defines retry limits for a sign-in challenge.
	ConfigChallengeMaxAttempts struct {
		Verify uint32
		Resend uint32
	}
)

// NewConfig creates and validates a signup service configuration.
func NewConfig() *Config {
	return &Config{
		VerificationNotificationTemplateID: env.StrDefault(
			"SIGNIN_VERIFICATION_NOTIFICATION_TEMPLATE_ID",
			DefaultVerificationNotificationTemplateID,
		),
		CompleteNotificationTemplateID: env.StrDefault(
			"SIGNIN_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteNotificationTemplateID,
		),
		// Challenges
		ChallengeSigninEmail: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"SIGNIN_EMAIL_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeSigninEmailNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"SIGNIN_EMAIL_CHALLENGE_TTL_PENDING",
					DefaultChallengeSigninEmailTTLPending,
				),
				Confirmed: env.DurDefault(
					"SIGNIN_EMAIL_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeSigninEmailTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"SIGNIN_EMAIL_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeSigninEmailMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"SIGNIN_EMAIL_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeSigninEmailMaxAttemptsResend,
				),
			},
		},
		ChallengeEmailMFA: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"SIGNIN_EMAIL_MFA_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeEmailMFANotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"SIGNIN_EMAIL_MFA_CHALLENGE_TTL_PENDING",
					DefaultChallengeEmailMFATTLPending,
				),
				Confirmed: env.DurDefault(
					"SIGNIN_EMAIL_MFA_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeEmailMFATTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"SIGNIN_EMAIL_MFA_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeEmailMFAMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"SIGNIN_EMAIL_MFA_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeEmailMFAMaxAttemptsResend,
				),
			},
		},
		ChallengeTelegramMFA: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"SIGNIN_TELEGRAM_MFA_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeTelegramMFANotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"SIGNIN_TELEGRAM_MFA_CHALLENGE_TTL_PENDING",
					DefaultChallengeTelegramMFATTLPending,
				),
				Confirmed: env.DurDefault(
					"SIGNIN_TELEGRAM_MFA_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeTelegramMFATTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"SIGNIN_TELEGRAM_MFA_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeTelegramMFAMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"SIGNIN_TELEGRAM_MFA_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeTelegramMFAMaxAttemptsResend,
				),
			},
		},
	}
}
