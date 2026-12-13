// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// Authenticator

	// DefaultCompleteCreateAuthenticatorMFANotificationTemplateID is the
	// default template used after creating an authenticator MFA.
	DefaultCompleteCreateAuthenticatorMFANotificationTemplateID = "identity-create-authenticator-mfa-complete"
	// DefaultCompleteDeleteAuthenticatorMFANotificationTemplateID is the
	// default template used after deleting an authenticator MFA.
	DefaultCompleteDeleteAuthenticatorMFANotificationTemplateID = "identity-delete-authenticator-mfa-complete"

	// Email

	// DefaultChallengeCreateEmailMFANotificationTemplateID is the default
	// template for creating email MFA challenges.
	DefaultChallengeCreateEmailMFANotificationTemplateID = "identity-create-email-mfa-challenge"
	// DefaultChallengeCreateEmailMFATTLPending is the default pending TTL
	// for creating email MFA challenges.
	DefaultChallengeCreateEmailMFATTLPending = 10 * time.Minute
	// DefaultChallengeCreateEmailMFATTLConfirmed is the default confirmed
	// TTL for creating email MFA challenges.
	DefaultChallengeCreateEmailMFATTLConfirmed = 10 * time.Minute
	// DefaultChallengeCreateEmailMFAMaxAttemptsVerify is the default
	// verification attempt limit for email MFA challenges.
	DefaultChallengeCreateEmailMFAMaxAttemptsVerify = 10
	// DefaultChallengeCreateEmailMFAMaxAttemptsResend is the default resend
	// attempt limit for email MFA challenges.
	DefaultChallengeCreateEmailMFAMaxAttemptsResend = 5
	// DefaultCompleteCreateEmailMFANotificationTemplateID is the default
	// template used after creating email MFA.
	DefaultCompleteCreateEmailMFANotificationTemplateID = "identity-create-email-mfa-complete"

	// DefaultChallengeDeleteEmailMFANotificationTemplateID is the default
	// template for deleting email MFA challenges.
	DefaultChallengeDeleteEmailMFANotificationTemplateID = "identity-delete-email-mfa-challenge"
	// DefaultChallengeDeleteEmailMFATTLPending is the default pending TTL
	// for deleting email MFA challenges.
	DefaultChallengeDeleteEmailMFATTLPending = 10 * time.Minute
	// DefaultChallengeDeleteEmailMFATTLConfirmed is the default confirmed
	// TTL for deleting email MFA challenges.
	DefaultChallengeDeleteEmailMFATTLConfirmed = 10 * time.Minute
	// DefaultChallengeDeleteEmailMFAMaxAttemptsVerify is the default
	// verification attempt limit for deleting email MFA challenges.
	DefaultChallengeDeleteEmailMFAMaxAttemptsVerify = 10
	// DefaultChallengeDeleteEmailMFAMaxAttemptsResend is the default resend
	// attempt limit for deleting email MFA challenges.
	DefaultChallengeDeleteEmailMFAMaxAttemptsResend = 5
	// DefaultCompleteDeleteEmailMFANotificationTemplateID is the default
	// template used after deleting email MFA.
	DefaultCompleteDeleteEmailMFANotificationTemplateID = "identity-delete-email-mfa-complete"

	// Telegram

	// DefaultChallengeCreateTelegramMFANotificationTemplateID is the default
	// template for creating Telegram MFA challenges.
	DefaultChallengeCreateTelegramMFANotificationTemplateID = "identity-create-telegram-mfa-challenge"
	// DefaultChallengeCreateTelegramMFATTLPending is the default pending
	// TTL for creating Telegram MFA challenges.
	DefaultChallengeCreateTelegramMFATTLPending = 10 * time.Minute
	// DefaultChallengeCreateTelegramMFATTLConfirmed is the default confirmed
	// TTL for creating Telegram MFA challenges.
	DefaultChallengeCreateTelegramMFATTLConfirmed = 10 * time.Minute
	// DefaultChallengeCreateTelegramMFAMaxAttemptsVerify is the default
	// verification attempt limit for Telegram MFA challenges.
	DefaultChallengeCreateTelegramMFAMaxAttemptsVerify = 10
	// DefaultChallengeCreateTelegramMFAMaxAttemptsResend is the default
	// resend attempt limit for Telegram MFA challenges.
	DefaultChallengeCreateTelegramMFAMaxAttemptsResend = 5
	// DefaultCompleteCreateTelegramMFANotificationTemplateID is the default
	// template used after creating Telegram MFA.
	DefaultCompleteCreateTelegramMFANotificationTemplateID = "identity-create-telegram-mfa-complete"

	// DefaultChallengeDeleteTelegramMFANotificationTemplateID is the default
	// template for deleting Telegram MFA challenges.
	DefaultChallengeDeleteTelegramMFANotificationTemplateID = "identity-delete-telegram-mfa-challenge"
	// DefaultChallengeDeleteTelegramMFATTLPending is the default pending
	// TTL for deleting Telegram MFA challenges.
	DefaultChallengeDeleteTelegramMFATTLPending = 10 * time.Minute
	// DefaultChallengeDeleteTelegramMFATTLConfirmed is the default confirmed
	// TTL for deleting Telegram MFA challenges.
	DefaultChallengeDeleteTelegramMFATTLConfirmed = 10 * time.Minute
	// DefaultChallengeDeleteTelegramMFAMaxAttemptsVerify is the default
	// verification attempt limit for deleting Telegram MFA challenges.
	DefaultChallengeDeleteTelegramMFAMaxAttemptsVerify = 10
	// DefaultChallengeDeleteTelegramMFAMaxAttemptsResend is the default
	// resend attempt limit for deleting Telegram MFA challenges.
	DefaultChallengeDeleteTelegramMFAMaxAttemptsResend = 5
	// DefaultCompleteDeleteTelegramMFANotificationTemplateID is the default
	// template used after deleting Telegram MFA.
	DefaultCompleteDeleteTelegramMFANotificationTemplateID = "identity-delete-telegram-mfa-complete"
)

type (
	// Config defines the users service configuration.
	Config struct {
		// Authenticator
		CompleteCreateAuthenticatorMFANotificationTemplateID string
		CompleteDeleteAuthenticatorMFANotificationTemplateID string
		// Email
		ChallengeCreateEmailMFA                      ConfigChallenge
		ChallengeDeleteEmailMFA                      ConfigChallenge
		CompleteCreateEmailMFANotificationTemplateID string
		CompleteDeleteEmailMFANotificationTemplateID string
		// Telegram
		ChallengeCreateTelegramMFA                      ConfigChallenge
		ChallengeDeleteTelegramMFA                      ConfigChallenge
		CompleteCreateTelegramMFANotificationTemplateID string
		CompleteDeleteTelegramMFANotificationTemplateID string
	}

	// ConfigChallenge stores the template and limits for an MFA challenge.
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
		// Authenticator
		CompleteCreateAuthenticatorMFANotificationTemplateID: env.StrDefault(
			"MFA_CREATE_AUTHENTICATOR_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteCreateAuthenticatorMFANotificationTemplateID,
		),
		CompleteDeleteAuthenticatorMFANotificationTemplateID: env.StrDefault(
			"MFA_DELETE_AUTHENTICATOR_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteDeleteAuthenticatorMFANotificationTemplateID,
		),
		// Email
		ChallengeCreateEmailMFA: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"MFA_CREATE_EMAIL_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeDeleteEmailMFANotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"MFA_CREATE_EMAIL_CHALLENGE_TTL_PENDING",
					DefaultChallengeDeleteEmailMFATTLPending,
				),
				Confirmed: env.DurDefault(
					"MFA_CREATE_EMAIL_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeDeleteEmailMFATTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"MFA_CREATE_EMAIL_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeDeleteEmailMFAMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"MFA_CREATE_EMAIL_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeDeleteEmailMFAMaxAttemptsResend,
				),
			},
		},
		ChallengeDeleteEmailMFA: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"MFA_DELETE_EMAIL_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeDeleteEmailMFANotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"MFA_DELETE_EMAIL_CHALLENGE_TTL_PENDING",
					DefaultChallengeDeleteEmailMFATTLPending,
				),
				Confirmed: env.DurDefault(
					"MFA_DELETE_EMAIL_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeDeleteEmailMFATTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"MFA_DELETE_EMAIL_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeDeleteEmailMFAMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"MFA_DELETE_EMAIL_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeDeleteEmailMFAMaxAttemptsResend,
				),
			},
		},
		CompleteCreateEmailMFANotificationTemplateID: env.StrDefault(
			"MFA_CREATE_EMAIL_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteCreateEmailMFANotificationTemplateID,
		),
		CompleteDeleteEmailMFANotificationTemplateID: env.StrDefault(
			"MFA_DELETE_EMAIL_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteDeleteEmailMFANotificationTemplateID,
		),
		// Telegram
		ChallengeCreateTelegramMFA: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"MFA_CREATE_TELEGRAM_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeDeleteTelegramMFANotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"MFA_CREATE_TELEGRAM_CHALLENGE_TTL_PENDING",
					DefaultChallengeDeleteTelegramMFATTLPending,
				),
				Confirmed: env.DurDefault(
					"MFA_CREATE_TELEGRAM_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeDeleteTelegramMFATTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"MFA_CREATE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeDeleteTelegramMFAMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"MFA_CREATE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeDeleteTelegramMFAMaxAttemptsResend,
				),
			},
		},
		ChallengeDeleteTelegramMFA: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"MFA_DELETE_TELEGRAM_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeDeleteTelegramMFANotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"MFA_DELETE_TELEGRAM_CHALLENGE_TTL_PENDING",
					DefaultChallengeDeleteTelegramMFATTLPending,
				),
				Confirmed: env.DurDefault(
					"MFA_DELETE_TELEGRAM_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeDeleteTelegramMFATTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"MFA_DELETE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeDeleteTelegramMFAMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"MFA_DELETE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeDeleteTelegramMFAMaxAttemptsResend,
				),
			},
		},
		CompleteCreateTelegramMFANotificationTemplateID: env.StrDefault(
			"MFA_CREATE_TELEGRAM_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteCreateTelegramMFANotificationTemplateID,
		),
		CompleteDeleteTelegramMFANotificationTemplateID: env.StrDefault(
			"MFA_DELETE_TELEGRAM_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteDeleteTelegramMFANotificationTemplateID,
		),
	}
}
