// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/channels"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	"go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

type (
	// ServiceConfig provides accounts service configuration.
	ServiceConfig struct {
		Config                     *Config
		Logger                     *slog.Logger
		AccountsRepository         accountsrepo.Repository
		AccountsNotifications      accountsnotify.Notifications
		ChannelsEmailRepository    channelsemailrepo.Repository
		ChannelsTelegramRepository channelstelegramrepo.Repository
		ServiceToken               string
		ChallengesServiceClient    challengeservicev1.ChallengesServiceClient
	}

	service struct {
		config                     *Config
		logger                     *slog.Logger
		accountsRepository         accountsrepo.Repository
		accountsNotifications      accountsnotify.Notifications
		channelsEmailRepository    channelsemailrepo.Repository
		channelsTelegramRepository channelstelegramrepo.Repository
		serviceToken               string
		challengesServiceClient    challengeservicev1.ChallengesServiceClient
	}
)

const (
	// Email
	challengeCreateEmailChannelAction = "create_email_channel"
	challengeUpdateEmailChannelAction = "update_email_channel"
	challengeDeleteEmailChannelAction = "delete_email_channel"
	// Telegram
	challengeCreateTelegramChannelAction = "create_telegram_channel"
	challengeUpdateTelegramChannelAction = "update_telegram_channel"
	challengeDeleteTelegramChannelAction = "delete_telegram_channel"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) channels.Channels {
	return &service{
		config:                     config.Config,
		logger:                     config.Logger,
		accountsRepository:         config.AccountsRepository,
		accountsNotifications:      config.AccountsNotifications,
		channelsEmailRepository:    config.ChannelsEmailRepository,
		channelsTelegramRepository: config.ChannelsTelegramRepository,
		serviceToken:               config.ServiceToken,
		challengesServiceClient:    config.ChallengesServiceClient,
	}
}

// BeginCreateEmailChannel starts a challenge to create an email channel.
func (s *service) BeginCreateEmailChannel(
	ctx context.Context,
	data channels.CreateEmailChannelData,
) (string, error) {
	data.Address = strings.ToLower(data.Address)

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Email != nil {
		return "", channels.ErrChannelAlreadyExists
	}

	// Search email address
	if res, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			AccountID: []uint64{},
			Address:   []string{data.Address},
		},
	); err != nil {
		return "", fmt.Errorf("search email channel by address: %w", err)
	} else if len(res) > 0 {
		return "", channels.ErrAddressAlreadyExists
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
			"username": account.Username,
			"address":  data.Address,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			strconv.FormatUint(account.ID, 10),
			data.Address,
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeCreateEmailChannelAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeCreateEmailChannel.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
						ToEmail: data.Address,
					},
					Telegram: nil,
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeCreateEmailChannel.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeCreateEmailChannel.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeCreateEmailChannel.MaxAttempts.Verify,
				Resend: s.config.ChallengeCreateEmailChannel.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteCreateEmailChannel completes the email channel creation challenge.
func (s *service) CompleteCreateEmailChannel(
	ctx context.Context,
	challengeID string,
) error {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeCreateEmailChannelAction {
		return channels.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &channels.CreateEmailChannelData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload.AccountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Email != nil {
		return channels.ErrChannelAlreadyExists
	}

	// Search email address
	if res, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			AccountID: []uint64{},
			Address:   []string{payload.Address},
		},
	); err != nil {
		return fmt.Errorf("search email channel by address: %w", err)
	} else if len(res) > 0 {
		return channels.ErrAddressAlreadyExists
	}

	// Create email channel
	if _, err := s.channelsEmailRepository.Create(
		ctx,
		channelsemailrepo.CreateData{
			AccountID: payload.AccountID,
			Address:   payload.Address,
		},
	); err != nil {
		return fmt.Errorf("create email channel: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteCreateEmailChannelNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}

// BeginUpdateEmailChannel starts a challenge to update an email channel.
func (s *service) BeginUpdateEmailChannel(
	ctx context.Context,
	data channels.UpdateEmailChannelData,
) (string, error) {
	data.Address = strings.ToLower(data.Address)

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Email == nil {
		return "", channels.ErrChannelNotFound
	}

	// Search email address
	if res, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			AccountID: []uint64{},
			Address:   []string{data.Address},
		},
	); err != nil {
		return "", fmt.Errorf("search email channel by address: %w", err)
	} else if len(res) > 0 {
		return "", channels.ErrAddressAlreadyExists
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
			"username": account.Username,
			"address":  data.Address,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			strconv.FormatUint(account.ID, 10),
			data.Address,
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeUpdateEmailChannelAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeUpdateEmailChannel.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
						ToEmail: data.Address,
					},
					Telegram: nil,
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeUpdateEmailChannel.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeUpdateEmailChannel.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeUpdateEmailChannel.MaxAttempts.Verify,
				Resend: s.config.ChallengeUpdateEmailChannel.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteUpdateEmailChannel completes the email channel update challenge.
func (s *service) CompleteUpdateEmailChannel(
	ctx context.Context,
	challengeID string,
) error {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeUpdateEmailChannelAction {
		return channels.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &channels.UpdateEmailChannelData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload.AccountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Email == nil {
		return channels.ErrChannelNotFound
	}

	// Search email address
	if res, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			Address: []string{payload.Address},
		},
	); err != nil {
		return fmt.Errorf("search email channel by address: %w", err)
	} else if len(res) > 0 {
		return channels.ErrAddressAlreadyExists
	}

	// Update email channel
	if err := s.channelsEmailRepository.Update(
		ctx,
		payload.AccountID,
		channelsemailrepo.UpdateData{
			Address: new(payload.Address),
		},
	); err != nil {
		return fmt.Errorf("update email channel: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteUpdateEmailChannelNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}

// BeginDeleteEmailChannel starts a challenge to delete an email channel.
func (s *service) BeginDeleteEmailChannel(
	ctx context.Context,
	accountID uint64,
) (string, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Email == nil {
		return "", channels.ErrChannelNotFound
	}

	// Check last channel
	if len(account.GetChannels()) <= 1 {
		return "", channels.ErrLastChannel
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"id":       account.ID,
			"username": account.Username,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			strconv.FormatUint(account.ID, 10),
			account.Channels.Email.Address,
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeDeleteEmailChannelAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeDeleteEmailChannel.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
						ToEmail: account.Channels.Email.Address,
					},
					Telegram: nil,
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeDeleteEmailChannel.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeDeleteEmailChannel.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeDeleteEmailChannel.MaxAttempts.Verify,
				Resend: s.config.ChallengeDeleteEmailChannel.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteDeleteEmailChannel completes the email channel deletion challenge.
func (s *service) CompleteDeleteEmailChannel(
	ctx context.Context,
	challengeID string,
) error {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeDeleteEmailChannelAction {
		return channels.ErrInvalidChallenge
	}

	// Deserialize payload
	var accountID uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&accountID,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Email == nil {
		return channels.ErrChannelNotFound
	}

	// Check last channel
	if len(account.GetChannels()) <= 1 {
		return channels.ErrLastChannel
	}

	// Delete email channel
	if err := s.channelsEmailRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete email channel: %w", err)
	}

	account.Channels.Email = nil

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteDeleteEmailChannelNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}

// BeginCreateTelegramChannel starts a challenge to create a Telegram channel.
func (s *service) BeginCreateTelegramChannel(
	ctx context.Context,
	data channels.CreateTelegramChannelData,
) (string, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Telegram != nil {
		return "", channels.ErrChannelAlreadyExists
	}

	// Search chat id
	if res, err := s.channelsTelegramRepository.Search(
		ctx,
		channelstelegramrepo.SearchData{
			ChatID: []int64{data.ChatID},
		},
	); err != nil {
		return "", fmt.Errorf("search telegram channel by chat id: %w", err)
	} else if len(res) > 0 {
		return "", channels.ErrChatIDAlreadyExists
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
			"username": account.Username,
			"chat_id":  data.ChatID,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			strconv.FormatUint(account.ID, 10),
			strconv.FormatInt(data.ChatID, 10),
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeCreateTelegramChannelAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeCreateTelegramChannel.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: nil,
					Telegram: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
						ChatId: data.ChatID,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeCreateTelegramChannel.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeCreateTelegramChannel.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeCreateTelegramChannel.MaxAttempts.Verify,
				Resend: s.config.ChallengeCreateTelegramChannel.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteCreateTelegramChannel completes the Telegram channel creation challenge.
func (s *service) CompleteCreateTelegramChannel(
	ctx context.Context,
	challengeID string,
) error {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeCreateTelegramChannelAction {
		return channels.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &channels.CreateTelegramChannelData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload.AccountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Telegram != nil {
		return channels.ErrChannelAlreadyExists
	}

	// Search telegram chat id
	if res, err := s.channelsTelegramRepository.Search(
		ctx,
		channelstelegramrepo.SearchData{
			ChatID: []int64{payload.ChatID},
		},
	); err != nil {
		return fmt.Errorf("search telegram channel by chat id: %w", err)
	} else if len(res) > 0 {
		return channels.ErrChatIDAlreadyExists
	}

	// Create telegram channel
	if _, err := s.channelsTelegramRepository.Create(
		ctx,
		channelstelegramrepo.CreateData{
			AccountID: payload.AccountID,
			ChatID:    payload.ChatID,
		},
	); err != nil {
		return fmt.Errorf("create telegram channel: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteCreateTelegramChannelNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}

// BeginUpdateTelegramChannel starts a challenge to update a Telegram channel.
func (s *service) BeginUpdateTelegramChannel(
	ctx context.Context,
	data channels.UpdateTelegramChannelData,
) (string, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Telegram == nil {
		return "", channels.ErrChannelNotFound
	}

	// Search telegram chat id
	if res, err := s.channelsTelegramRepository.Search(
		ctx,
		channelstelegramrepo.SearchData{
			ChatID: []int64{data.ChatID},
		},
	); err != nil {
		return "", fmt.Errorf("search telegram channel by chat id: %w", err)
	} else if len(res) > 0 {
		return "", channels.ErrChatIDAlreadyExists
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
			"username": account.Username,
			"chat_id":  data.ChatID,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			strconv.FormatUint(account.ID, 10),
			strconv.FormatInt(data.ChatID, 10),
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeUpdateTelegramChannelAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeUpdateTelegramChannel.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: nil,
					Telegram: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
						ChatId: data.ChatID,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeUpdateTelegramChannel.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeUpdateTelegramChannel.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeUpdateTelegramChannel.MaxAttempts.Verify,
				Resend: s.config.ChallengeUpdateTelegramChannel.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteUpdateTelegramChannel completes the Telegram channel update challenge.
func (s *service) CompleteUpdateTelegramChannel(
	ctx context.Context,
	challengeID string,
) error {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeUpdateTelegramChannelAction {
		return channels.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &channels.UpdateTelegramChannelData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload.AccountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Telegram == nil {
		return channels.ErrChannelNotFound
	}

	// Search telegram chat id
	if res, err := s.channelsTelegramRepository.Search(
		ctx,
		channelstelegramrepo.SearchData{
			ChatID: []int64{payload.ChatID},
		},
	); err != nil {
		return fmt.Errorf("search telegram channel by chat id: %w", err)
	} else if len(res) > 0 {
		return channels.ErrChatIDAlreadyExists
	}

	// Update telegram channel
	if err := s.channelsTelegramRepository.Update(
		ctx,
		payload.AccountID,
		channelstelegramrepo.UpdateData{
			ChatID: new(payload.ChatID),
		},
	); err != nil {
		return fmt.Errorf("update telegram channel: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteUpdateTelegramChannelNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}

// BeginDeleteTelegramChannel starts a challenge to delete a Telegram channel.
func (s *service) BeginDeleteTelegramChannel(
	ctx context.Context,
	accountID uint64,
) (string, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Telegram == nil {
		return "", channels.ErrChannelNotFound
	}

	// Check last channel
	if len(account.GetChannels()) <= 1 {
		return "", channels.ErrLastChannel
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"id":       account.ID,
			"username": account.Username,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			strconv.FormatUint(account.ID, 10),
			strconv.FormatInt(account.Channels.Telegram.ChatID, 10),
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeDeleteTelegramChannelAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeDeleteTelegramChannel.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: nil,
					Telegram: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
						ChatId: account.Channels.Telegram.ChatID,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeDeleteTelegramChannel.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeDeleteTelegramChannel.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeDeleteTelegramChannel.MaxAttempts.Verify,
				Resend: s.config.ChallengeDeleteTelegramChannel.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteDeleteTelegramChannel completes the Telegram channel deletion challenge.
func (s *service) CompleteDeleteTelegramChannel(
	ctx context.Context,
	challengeID string,
) error {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeDeleteTelegramChannelAction {
		return channels.ErrInvalidChallenge
	}

	// Deserialize payload
	var accountID uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&accountID,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check channel exist
	if account.Channels.Telegram == nil {
		return channels.ErrChannelNotFound
	}

	// Check last channel
	if len(account.GetChannels()) <= 1 {
		return channels.ErrLastChannel
	}

	// Delete telegram channel
	if err := s.channelsTelegramRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete telegram channel: %w", err)
	}

	account.Channels.Telegram = nil

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteDeleteTelegramChannelNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}

// Helpers

func (s *service) newOutgoingContext(ctx context.Context) context.Context {
	return metadata.NewOutgoingContext(
		ctx,
		metadata.New(
			map[string]string{
				"authorization": "Bearer " + s.serviceToken,
			},
		),
	)
}
