//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package email

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	channelsrepopostgres "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/email/repository/postgres"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup/strategy"
	channelsrrepop "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	"go.microcore.dev/runtime/db/postgres"
	"go.microcore.dev/runtime/log"
)

func Init(postgresManager postgres.Manager) (strategy.Strategy, error) {
	wire.Build(
		newLogger,
		newChannelsRepository,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/signup/strategy/email")
}

func newChannelsRepository(
	postgresManager postgres.Manager,
) (channelsrrepop.Repository, error) {
	repository, err := channelsrepopostgres.Init(
		&channelsrepopostgres.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init email strategy repository: %w", err)
	}

	return repository, nil
}

func newService(
	logger *slog.Logger,
	channelsRepository channelsrrepop.Repository,
) strategy.Strategy {
	return NewService(
		&ServiceConfig{
			Logger:             logger,
			ChannelsRepository: channelsRepository,
		},
	)
}
