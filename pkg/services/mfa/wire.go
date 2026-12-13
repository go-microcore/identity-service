//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

import (
	"log/slog"

	"github.com/google/wire"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/mfa"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthenticatorotp "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
	mfaauthenticatorrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/repository"
	mfaemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/email/repository"
	mfatelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/telegram/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		AccountsRepository            accountsrepo.Repository
		AccountsNotifications         accountsnotify.Notifications
		CredentialPasswordsHashing    credpasshashing.Hashing
		CredentialPasswordsRepository credpassrepo.Repository
		ChannelsEmailRepository       channelsemailrepo.Repository
		ChannelsTelegramRepository    channelstelegramrepo.Repository
		MFAAuthenticatorRepository    mfaauthenticatorrepo.Repository
		MFAAuthenticatorOTP           mfaauthenticatorotp.Adapter
		MFAEmailRepository            mfaemailrepo.Repository
		MFATelegramRepository         mfatelegramrepo.Repository
		ServiceToken                  string
		ChallengesServiceClient       challengeservicev1.ChallengesServiceClient
	}
)

func Init(opts *Options) (mfa.MFA, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/mfa")
}

func newService(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) mfa.MFA {
	return NewService(
		&ServiceConfig{
			Config:                        config,
			Logger:                        logger,
			AccountsRepository:            opts.AccountsRepository,
			AccountsNotifications:         opts.AccountsNotifications,
			CredentialPasswordsHashing:    opts.CredentialPasswordsHashing,
			CredentialPasswordsRepository: opts.CredentialPasswordsRepository,
			ChannelsEmailRepository:       opts.ChannelsEmailRepository,
			ChannelsTelegramRepository:    opts.ChannelsTelegramRepository,
			MFAAuthenticatorRepository:    opts.MFAAuthenticatorRepository,
			MFAAuthenticatorOTP:           opts.MFAAuthenticatorOTP,
			MFAEmailRepository:            opts.MFAEmailRepository,
			MFATelegramRepository:         opts.MFATelegramRepository,
			ServiceToken:                  opts.ServiceToken,
			ChallengesServiceClient:       opts.ChallengesServiceClient,
		},
	)
}
