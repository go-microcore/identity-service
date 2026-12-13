//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"log/slog"

	"github.com/google/wire"
	authservicev1 "go.microcore.dev/auth-contract/gen/microcore/auth/service/v1"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/signin"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthotp "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		AccountsRepository            accountsrepo.Repository
		AccountsNotifications         accountsnotify.Notifications
		ChannelsEmailRepository       channelsemailrepo.Repository
		CredentialPasswordsHashing    credpasshashing.Hashing
		CredentialPasswordsRepository credpassrepo.Repository
		MFAAuthenticatorOTP           mfaauthotp.Adapter
		ServiceToken                  string
		ChallengesServiceClient       challengeservicev1.ChallengesServiceClient
		AuthTokensServiceClient       authservicev1.TokensServiceClient
	}
)

func Init(opts *Options) (signin.Signin, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/signin")
}

func newService(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) signin.Signin {
	return NewService(
		&ServiceConfig{
			Config:                        config,
			Logger:                        logger,
			AccountsRepository:            opts.AccountsRepository,
			AccountsNotifications:         opts.AccountsNotifications,
			ChannelsEmailRepository:       opts.ChannelsEmailRepository,
			CredentialPasswordsHashing:    opts.CredentialPasswordsHashing,
			CredentialPasswordsRepository: opts.CredentialPasswordsRepository,
			MFAAuthenticatorOTP:           opts.MFAAuthenticatorOTP,
			ServiceToken:                  opts.ServiceToken,
			ChallengesServiceClient:       opts.ChallengesServiceClient,
			AuthTokensServiceClient:       opts.AuthTokensServiceClient,
		},
	)
}
