//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package history

import (
	"log/slog"

	"github.com/google/wire"
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/history"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		AuditLogsServiceClient auditservicev1.LogsServiceClient
		ServiceToken           string
	}
)

func Init(opts *Options) (history.History, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/history")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) history.History {
	return NewService(
		&ServiceConfig{
			Logger:                 logger,
			AuditLogsServiceClient: opts.AuditLogsServiceClient,
			ServiceToken:           opts.ServiceToken,
		},
	)
}
