//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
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
		MFAEmailRepository            mfaemailrepo.Repository
		MFATelegramRepository         mfatelegramrepo.Repository
	}
)

func Init(opts *Options) (accounts.Accounts, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/accounts")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) accounts.Accounts {
	return NewService(
		&ServiceConfig{
			Logger:                        logger,
			AccountsRepository:            opts.AccountsRepository,
			AccountsNotifications:         opts.AccountsNotifications,
			CredentialPasswordsHashing:    opts.CredentialPasswordsHashing,
			CredentialPasswordsRepository: opts.CredentialPasswordsRepository,
			ChannelsEmailRepository:       opts.ChannelsEmailRepository,
			ChannelsTelegramRepository:    opts.ChannelsTelegramRepository,
			MFAAuthenticatorRepository:    opts.MFAAuthenticatorRepository,
			MFAEmailRepository:            opts.MFAEmailRepository,
			MFATelegramRepository:         opts.MFATelegramRepository,
		},
	)
}
