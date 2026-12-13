// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// Email

	// DefaultChallengeCreateEmailChannelNotificationTemplateID is the
	// default template for creating email channel challenges.
	DefaultChallengeCreateEmailChannelNotificationTemplateID = "identity-create-email-channel-challenge"
	// DefaultChallengeCreateEmailChannelTTLPending is the default pending
	// TTL for creating email channel challenges.
	DefaultChallengeCreateEmailChannelTTLPending = 10 * time.Minute
	// DefaultChallengeCreateEmailChannelTTLConfirmed is the default
	// confirmed TTL for creating email channel challenges.
	DefaultChallengeCreateEmailChannelTTLConfirmed = 10 * time.Minute
	// DefaultChallengeCreateEmailChannelMaxAttemptsVerify is the default
	// verification attempt limit for creating email channel challenges.
	DefaultChallengeCreateEmailChannelMaxAttemptsVerify = 10
	// DefaultChallengeCreateEmailChannelMaxAttemptsResend is the default
	// resend attempt limit for creating email channel challenges.
	DefaultChallengeCreateEmailChannelMaxAttemptsResend = 5
	// DefaultCompleteCreateEmailChannelNotificationTemplateID is the default
	// template used after creating an email channel.
	DefaultCompleteCreateEmailChannelNotificationTemplateID = "identity-create-email-channel-complete"

	// DefaultChallengeUpdateEmailChannelNotificationTemplateID is the
	// default template for updating email channel challenges.
	DefaultChallengeUpdateEmailChannelNotificationTemplateID = "identity-update-email-channel-challenge"
	// DefaultChallengeUpdateEmailChannelTTLPending is the default pending
	// TTL for updating email channel challenges.
	DefaultChallengeUpdateEmailChannelTTLPending = 10 * time.Minute
	// DefaultChallengeUpdateEmailChannelTTLConfirmed is the default
	// confirmed TTL for updating email channel challenges.
	DefaultChallengeUpdateEmailChannelTTLConfirmed = 10 * time.Minute
	// DefaultChallengeUpdateEmailChannelMaxAttemptsVerify is the default
	// verification attempt limit for updating email channel challenges.
	DefaultChallengeUpdateEmailChannelMaxAttemptsVerify = 10
	// DefaultChallengeUpdateEmailChannelMaxAttemptsResend is the default
	// resend attempt limit for updating email channel challenges.
	DefaultChallengeUpdateEmailChannelMaxAttemptsResend = 5
	// DefaultCompleteUpdateEmailChannelNotificationTemplateID is the default
	// template used after updating an email channel.
	DefaultCompleteUpdateEmailChannelNotificationTemplateID = "identity-update-email-channel-complete"

	// DefaultChallengeDeleteEmailChannelNotificationTemplateID is the
	// default template for deleting email channel challenges.
	DefaultChallengeDeleteEmailChannelNotificationTemplateID = "identity-delete-email-channel-challenge"
	// DefaultChallengeDeleteEmailChannelTTLPending is the default pending
	// TTL for deleting email channel challenges.
	DefaultChallengeDeleteEmailChannelTTLPending = 10 * time.Minute
	// DefaultChallengeDeleteEmailChannelTTLConfirmed is the default
	// confirmed TTL for deleting email channel challenges.
	DefaultChallengeDeleteEmailChannelTTLConfirmed = 10 * time.Minute
	// DefaultChallengeDeleteEmailChannelMaxAttemptsVerify is the default
	// verification attempt limit for deleting email channel challenges.
	DefaultChallengeDeleteEmailChannelMaxAttemptsVerify = 10
	// DefaultChallengeDeleteEmailChannelMaxAttemptsResend is the default
	// resend attempt limit for deleting email channel challenges.
	DefaultChallengeDeleteEmailChannelMaxAttemptsResend = 5
	// DefaultCompleteDeleteEmailChannelNotificationTemplateID is the default
	// template used after deleting an email channel.
	DefaultCompleteDeleteEmailChannelNotificationTemplateID = "identity-delete-email-channel-complete"

	// Telegram

	// DefaultChallengeCreateTelegramChannelNotificationTemplateID is the
	// default template for creating Telegram channel challenges.
	DefaultChallengeCreateTelegramChannelNotificationTemplateID = "identity-create-telegram-channel-challenge"
	// DefaultChallengeCreateTelegramChannelTTLPending is the default pending
	// TTL for creating Telegram channel challenges.
	DefaultChallengeCreateTelegramChannelTTLPending = 10 * time.Minute
	// DefaultChallengeCreateTelegramChannelTTLConfirmed is the default
	// confirmed TTL for creating Telegram channel challenges.
	DefaultChallengeCreateTelegramChannelTTLConfirmed = 10 * time.Minute
	// DefaultChallengeCreateTelegramChannelMaxAttemptsVerify is the default
	// verification attempt limit for creating Telegram channel challenges.
	DefaultChallengeCreateTelegramChannelMaxAttemptsVerify = 10
	// DefaultChallengeCreateTelegramChannelMaxAttemptsResend is the default
	// resend attempt limit for creating Telegram channel challenges.
	DefaultChallengeCreateTelegramChannelMaxAttemptsResend = 5
	// DefaultCompleteCreateTelegramChannelNotificationTemplateID is the
	// default template used after creating a Telegram channel.
	DefaultCompleteCreateTelegramChannelNotificationTemplateID = "identity-create-telegram-channel-complete"

	// DefaultChallengeUpdateTelegramChannelNotificationTemplateID is the
	// default template for updating Telegram channel challenges.
	DefaultChallengeUpdateTelegramChannelNotificationTemplateID = "identity-update-telegram-channel-challenge"
	// DefaultChallengeUpdateTelegramChannelTTLPending is the default pending
	// TTL for updating Telegram channel challenges.
	DefaultChallengeUpdateTelegramChannelTTLPending = 10 * time.Minute
	// DefaultChallengeUpdateTelegramChannelTTLConfirmed is the default
	// confirmed TTL for updating Telegram channel challenges.
	DefaultChallengeUpdateTelegramChannelTTLConfirmed = 10 * time.Minute
	// DefaultChallengeUpdateTelegramChannelMaxAttemptsVerify is the default
	// verification attempt limit for updating Telegram channel challenges.
	DefaultChallengeUpdateTelegramChannelMaxAttemptsVerify = 10
	// DefaultChallengeUpdateTelegramChannelMaxAttemptsResend is the default
	// resend attempt limit for updating Telegram channel challenges.
	DefaultChallengeUpdateTelegramChannelMaxAttemptsResend = 5
	// DefaultCompleteUpdateTelegramChannelNotificationTemplateID is the
	// default template used after updating a Telegram channel.
	DefaultCompleteUpdateTelegramChannelNotificationTemplateID = "identity-update-telegram-channel-complete"

	// DefaultChallengeDeleteTelegramChannelNotificationTemplateID is the
	// default template for deleting Telegram channel challenges.
	DefaultChallengeDeleteTelegramChannelNotificationTemplateID = "identity-delete-telegram-channel-challenge"
	// DefaultChallengeDeleteTelegramChannelTTLPending is the default pending
	// TTL for deleting Telegram channel challenges.
	DefaultChallengeDeleteTelegramChannelTTLPending = 10 * time.Minute
	// DefaultChallengeDeleteTelegramChannelTTLConfirmed is the default
	// confirmed TTL for deleting Telegram channel challenges.
	DefaultChallengeDeleteTelegramChannelTTLConfirmed = 10 * time.Minute
	// DefaultChallengeDeleteTelegramChannelMaxAttemptsVerify is the default
	// verification attempt limit for deleting Telegram channel challenges.
	DefaultChallengeDeleteTelegramChannelMaxAttemptsVerify = 10
	// DefaultChallengeDeleteTelegramChannelMaxAttemptsResend is the default
	// resend attempt limit for deleting Telegram channel challenges.
	DefaultChallengeDeleteTelegramChannelMaxAttemptsResend = 5
	// DefaultCompleteDeleteTelegramChannelNotificationTemplateID is the
	// default template used after deleting a Telegram channel.
	DefaultCompleteDeleteTelegramChannelNotificationTemplateID = "identity-delete-telegram-channel-complete"
)

type (
	// Config defines the users service configuration.
	Config struct {
		// Email
		ChallengeCreateEmailChannel                      ConfigChallenge
		ChallengeUpdateEmailChannel                      ConfigChallenge
		ChallengeDeleteEmailChannel                      ConfigChallenge
		CompleteCreateEmailChannelNotificationTemplateID string
		CompleteUpdateEmailChannelNotificationTemplateID string
		CompleteDeleteEmailChannelNotificationTemplateID string
		// Telegram
		ChallengeCreateTelegramChannel                      ConfigChallenge
		ChallengeUpdateTelegramChannel                      ConfigChallenge
		ChallengeDeleteTelegramChannel                      ConfigChallenge
		CompleteCreateTelegramChannelNotificationTemplateID string
		CompleteUpdateTelegramChannelNotificationTemplateID string
		CompleteDeleteTelegramChannelNotificationTemplateID string
	}

	// ConfigChallenge stores the template and limits for an email or Telegram channel challenge.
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
		// Email
		ChallengeCreateEmailChannel: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"CHANNELS_CREATE_EMAIL_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeCreateEmailChannelNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"CHANNELS_CREATE_EMAIL_CHALLENGE_TTL_PENDING",
					DefaultChallengeCreateEmailChannelTTLPending,
				),
				Confirmed: env.DurDefault(
					"CHANNELS_CREATE_EMAIL_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeCreateEmailChannelTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"CHANNELS_CREATE_EMAIL_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeCreateEmailChannelMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"CHANNELS_CREATE_EMAIL_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeCreateEmailChannelMaxAttemptsResend,
				),
			},
		},
		ChallengeUpdateEmailChannel: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"CHANNELS_UPDATE_EMAIL_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeUpdateEmailChannelNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"CHANNELS_UPDATE_EMAIL_CHALLENGE_TTL_PENDING",
					DefaultChallengeUpdateEmailChannelTTLPending,
				),
				Confirmed: env.DurDefault(
					"CHANNELS_UPDATE_EMAIL_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeUpdateEmailChannelTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"CHANNELS_UPDATE_EMAIL_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeUpdateEmailChannelMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"CHANNELS_UPDATE_EMAIL_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeUpdateEmailChannelMaxAttemptsResend,
				),
			},
		},
		ChallengeDeleteEmailChannel: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"CHANNELS_DELETE_EMAIL_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeDeleteEmailChannelNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"CHANNELS_DELETE_EMAIL_CHALLENGE_TTL_PENDING",
					DefaultChallengeDeleteEmailChannelTTLPending,
				),
				Confirmed: env.DurDefault(
					"CHANNELS_DELETE_EMAIL_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeDeleteEmailChannelTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"CHANNELS_DELETE_EMAIL_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeDeleteEmailChannelMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"CHANNELS_DELETE_EMAIL_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeDeleteEmailChannelMaxAttemptsResend,
				),
			},
		},
		CompleteCreateEmailChannelNotificationTemplateID: env.StrDefault(
			"CHANNELS_CREATE_EMAIL_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteCreateEmailChannelNotificationTemplateID,
		),
		CompleteUpdateEmailChannelNotificationTemplateID: env.StrDefault(
			"CHANNELS_UPDATE_EMAIL_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteUpdateEmailChannelNotificationTemplateID,
		),
		CompleteDeleteEmailChannelNotificationTemplateID: env.StrDefault(
			"CHANNELS_DELETE_EMAIL_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteDeleteEmailChannelNotificationTemplateID,
		),
		// Telegram
		ChallengeCreateTelegramChannel: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"CHANNELS_CREATE_TELEGRAM_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeCreateTelegramChannelNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"CHANNELS_CREATE_TELEGRAM_CHALLENGE_TTL_PENDING",
					DefaultChallengeCreateTelegramChannelTTLPending,
				),
				Confirmed: env.DurDefault(
					"CHANNELS_CREATE_TELEGRAM_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeCreateTelegramChannelTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"CHANNELS_CREATE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeCreateTelegramChannelMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"CHANNELS_CREATE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeCreateTelegramChannelMaxAttemptsResend,
				),
			},
		},
		ChallengeUpdateTelegramChannel: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"CHANNELS_UPDATE_TELEGRAM_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeUpdateTelegramChannelNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"CHANNELS_UPDATE_TELEGRAM_CHALLENGE_TTL_PENDING",
					DefaultChallengeUpdateTelegramChannelTTLPending,
				),
				Confirmed: env.DurDefault(
					"CHANNELS_UPDATE_TELEGRAM_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeUpdateTelegramChannelTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"CHANNELS_UPDATE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeUpdateTelegramChannelMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"CHANNELS_UPDATE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeUpdateTelegramChannelMaxAttemptsResend,
				),
			},
		},
		ChallengeDeleteTelegramChannel: ConfigChallenge{
			NotificationTemplateID: env.StrDefault(
				"CHANNELS_DELETE_TELEGRAM_CHALLENGE_NOTIFICATION_TEMPLATE_ID",
				DefaultChallengeDeleteTelegramChannelNotificationTemplateID,
			),
			TTL: ConfigChallengeTTL{
				Pending: env.DurDefault(
					"CHANNELS_DELETE_TELEGRAM_CHALLENGE_TTL_PENDING",
					DefaultChallengeDeleteTelegramChannelTTLPending,
				),
				Confirmed: env.DurDefault(
					"CHANNELS_DELETE_TELEGRAM_CHALLENGE_TTL_CONFIRMED",
					DefaultChallengeDeleteTelegramChannelTTLConfirmed,
				),
			},
			MaxAttempts: ConfigChallengeMaxAttempts{
				Verify: env.Uint32Default(
					"CHANNELS_DELETE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_VERIFY",
					DefaultChallengeDeleteTelegramChannelMaxAttemptsVerify,
				),
				Resend: env.Uint32Default(
					"CHANNELS_DELETE_TELEGRAM_CHALLENGE_MAX_ATTEMPTS_RESEND",
					DefaultChallengeDeleteTelegramChannelMaxAttemptsResend,
				),
			},
		},
		CompleteCreateTelegramChannelNotificationTemplateID: env.StrDefault(
			"CHANNELS_CREATE_TELEGRAM_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteCreateTelegramChannelNotificationTemplateID,
		),
		CompleteUpdateTelegramChannelNotificationTemplateID: env.StrDefault(
			"CHANNELS_UPDATE_TELEGRAM_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteUpdateTelegramChannelNotificationTemplateID,
		),
		CompleteDeleteTelegramChannelNotificationTemplateID: env.StrDefault(
			"CHANNELS_DELETE_TELEGRAM_COMPLETE_NOTIFICATION_TEMPLATE_ID",
			DefaultCompleteDeleteTelegramChannelNotificationTemplateID,
		),
	}
}
