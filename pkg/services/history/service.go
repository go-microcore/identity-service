// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package history

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/google/uuid"
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/history"
	"go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	// ServiceConfig provides history service configuration.
	ServiceConfig struct {
		Logger                 *slog.Logger
		AuditLogsServiceClient auditservicev1.LogsServiceClient
		ServiceToken           string
	}

	service struct {
		logger                 *slog.Logger
		auditLogsServiceClient auditservicev1.LogsServiceClient
		serviceToken           string
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) history.History {
	return &service{
		logger:                 config.Logger,
		auditLogsServiceClient: config.AuditLogsServiceClient,
		serviceToken:           config.ServiceToken,
	}
}

// GetAccountHistory returns the account history data for the provided account ID.
func (s *service) GetAccountHistory(
	ctx context.Context,
	accountID uint64,
	pagination history.GetAccountHistoryPaginationData,
) (*history.GetAccountHistoryResult, error) {
	// Get account history
	res, err := s.auditLogsServiceClient.SearchLogs(
		metadata.NewOutgoingContext(
			ctx,
			metadata.New(
				map[string]string{
					"authorization": "Bearer " + s.serviceToken,
				},
			),
		),
		&auditservicev1.SearchLogsRequest{
			ActorType: []auditservicev1.Log_Actor_Type{
				auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			},
			ActorId: []string{
				strconv.FormatUint(accountID, 10),
			},
			Pagination: &auditservicev1.SearchLogsRequest_Pagination{
				Page:       pagination.Page,
				Limit:      pagination.Limit,
				SortBy:     pagination.SortBy,
				Descending: pagination.Descending,
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search logs: %w", grpc.ParseError(err))
	}

	// Make res
	domainhistory := make([]domain.History, len(res.GetItems()))

	for i, log := range res.GetItems() {
		// Parse id
		id, err := uuid.Parse(log.GetId())
		if err != nil {
			return nil, fmt.Errorf("parse id: %s: %w", log.GetId(), err)
		}

		// Parse status
		var status domain.HistoryStatus

		switch log.GetResult().GetStatus() {
		case auditservicev1.Log_Result_LOG_RESULT_STATUS_SUCCESS:
			status = domain.HistoryStatusSuccess
		case auditservicev1.Log_Result_LOG_RESULT_STATUS_ERROR:
			status = domain.HistoryStatusError
		case auditservicev1.Log_Result_LOG_RESULT_STATUS_UNSPECIFIED:
		default:
			return nil, fmt.Errorf("parse status: %s: %w", log.GetId(), err)
		}

		domainhistory[i] = domain.History{
			ID:        id,
			Created:   log.GetCreated().AsTime(),
			Service:   log.GetAction().GetService(),
			Namespace: log.GetAction().GetNamespace(),
			Resource:  log.GetAction().GetResource(),
			Action:    log.GetAction().GetAction(),
			Metadata:  log.GetMetadata().AsMap(),
			Status:    status,
			Details:   log.GetResult().GetDetails().AsMap(),
			Client:    log.GetClient().AsMap(),
		}
	}

	return &history.GetAccountHistoryResult{
		Items:      domainhistory,
		Page:       res.GetPagination().GetPage(),
		Limit:      res.GetPagination().GetLimit(),
		SortBy:     res.GetPagination().GetSortBy(),
		Descending: res.GetPagination().GetDescending(),
		Total:      res.GetPagination().GetTotal(),
	}, nil
}
