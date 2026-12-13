//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package messaging

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
)

type (
	Options struct {
		Messaging    messaging.Manager
		ServiceToken string
	}
)

func Init(opts *Options) (notifications.Notifications, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/accounts/notifications/messaging")
}

func newAdapter(
	opts *Options,
	logger *slog.Logger,
) notifications.Notifications {
	return NewAdapter(
		&AdapterConfig{
			Logger:       logger,
			Messaging:    opts.Messaging,
			ServiceToken: opts.ServiceToken,
		},
	)
}
