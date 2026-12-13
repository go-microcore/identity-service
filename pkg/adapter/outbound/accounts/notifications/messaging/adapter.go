// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/runtime/messaging"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// AdapterConfig provides accounts passwords adapter configuration.
	AdapterConfig struct {
		Logger       *slog.Logger
		Messaging    messaging.Manager
		ServiceToken string
	}

	adapter struct {
		logger       *slog.Logger
		messaging    messaging.Manager
		serviceToken string
	}
)

const (
	notificationServiceName = "Notification"
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) notifications.Notifications {
	return &adapter{
		logger:       config.Logger,
		messaging:    config.Messaging,
		serviceToken: config.ServiceToken,
	}
}

func (a *adapter) Send(
	ctx context.Context,
	account *domain.Account,
	data notifications.SendData,
) error {
	if account == nil {
		return errors.New("account not set")
	}

	data.Variables["username"] = account.Username

	variables, err := structpb.NewStruct(data.Variables)
	if err != nil {
		return fmt.Errorf("map variables: %w", err)
	}

	scheduled := timestamppb.New(data.Scheduled)

	headers := messaging.Headers{
		"authorization": "Bearer " + a.serviceToken,
	}

	if account.Channels.Email != nil {
		if err := a.messaging.Publish(
			ctx,
			notificationServiceName,
			messaging.Message{
				Descriptor: messaging.Descriptor{
					Namespace: "Delivery",
					Resource:  "Email",
					Action:    "Send",
				},
				Headers: headers,
				Body: &notificationservicev1.SendEmailRequest{
					Id:         uuid.New().String(),
					TemplateId: data.TemplateID,
					ToEmail:    account.Channels.Email.Address,
					Variables:  variables,
					Metadata:   nil,
					Scheduled:  scheduled,
				},
			},
		); err != nil {
			return fmt.Errorf("send email: %w", err)
		}
	}

	if account.Channels.Telegram != nil {
		if err := a.messaging.Publish(
			ctx,
			notificationServiceName,
			messaging.Message{
				Descriptor: messaging.Descriptor{
					Namespace: "Delivery",
					Resource:  "Telegram",
					Action:    "Send",
				},
				Headers: headers,
				Body: &notificationservicev1.SendTelegramRequest{
					Id:         uuid.New().String(),
					TemplateId: data.TemplateID,
					ChatId:     account.Channels.Telegram.ChatID,
					Variables:  variables,
					Metadata:   nil,
					Scheduled:  scheduled,
				},
			},
		); err != nil {
			return fmt.Errorf("send telegram: %w", err)
		}
	}

	return nil
}
