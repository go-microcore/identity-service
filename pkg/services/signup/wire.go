//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup/strategy"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	strategyemailsa "go.microcore.dev/identity-service/pkg/services/signup/strategy/email"
	"go.microcore.dev/runtime/db/postgres"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		PostgresManager               postgres.Manager
		AccountsRepository            accountsrepo.Repository
		AccountsNotifications         accountsnotify.Notifications
		CredentialPasswordsHashing    credpasshashing.Hashing
		CredentialPasswordsRepository credpassrepo.Repository
		ServiceToken                  string
		ChallengesServiceClient       challengeservicev1.ChallengesServiceClient
	}
)

var (
	factories = map[string]func(postgres.Manager) (strategy.Strategy, error){
		"email": strategyemailsa.Init,
	}
)

func Init(opts *Options) (signup.Signup, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newStrategyAdapter,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/signup")
}

func newStrategyAdapter(
	opts *Options,
	config *Config,
) (strategy.Strategy, error) {
	factory, ok := factories[config.Channel]
	if !ok {
		return nil, fmt.Errorf("unsupported signup channel: %s", config.Channel)

	}

	strategy, err := factory(opts.PostgresManager)
	if err != nil {
		return nil, fmt.Errorf("init strategy service: %w", err)
	}

	return strategy, nil
}

func newService(
	config *Config,
	opts *Options,
	logger *slog.Logger,
	strategy strategy.Strategy,
) signup.Signup {
	return NewService(
		&ServiceConfig{
			Config:                        config,
			Logger:                        logger,
			Strategy:                      strategy,
			AccountsRepository:            opts.AccountsRepository,
			AccountsNotifications:         opts.AccountsNotifications,
			CredentialPasswordsHashing:    opts.CredentialPasswordsHashing,
			CredentialPasswordsRepository: opts.CredentialPasswordsRepository,
			ServiceToken:                  opts.ServiceToken,
			ChallengesServiceClient:       opts.ChallengesServiceClient,
		},
	)
}
