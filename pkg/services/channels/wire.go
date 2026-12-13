//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

import (
	"log/slog"

	"github.com/google/wire"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/channels"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		AccountsRepository         accountsrepo.Repository
		AccountsNotifications      accountsnotify.Notifications
		ChannelsEmailRepository    channelsemailrepo.Repository
		ChannelsTelegramRepository channelstelegramrepo.Repository
		ServiceToken               string
		ChallengesServiceClient    challengeservicev1.ChallengesServiceClient
	}
)

func Init(opts *Options) (channels.Channels, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/channels")
}

func newService(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) channels.Channels {
	return NewService(
		&ServiceConfig{
			Config:                     config,
			Logger:                     logger,
			AccountsRepository:         opts.AccountsRepository,
			AccountsNotifications:      opts.AccountsNotifications,
			ChannelsEmailRepository:    opts.ChannelsEmailRepository,
			ChannelsTelegramRepository: opts.ChannelsTelegramRepository,
			ServiceToken:               opts.ServiceToken,
			ChallengesServiceClient:    opts.ChallengesServiceClient,
		},
	)
}
