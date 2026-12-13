// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package passwords

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"time"

	"github.com/vmihailenco/msgpack/v5"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/passwords"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	"go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

type (
	// ServiceConfig provides mfa service configuration.
	ServiceConfig struct {
		Config                        *Config
		Logger                        *slog.Logger
		AccountsRepository            accountsrepo.Repository
		AccountsNotifications         accountsnotify.Notifications
		CredentialPasswordsHashing    credpasshashing.Hashing
		CredentialPasswordsRepository credpassrepo.Repository
		ChannelsEmailRepository       channelsemailrepo.Repository
		ChannelsTelegramRepository    channelstelegramrepo.Repository
		ServiceToken                  string
		ChallengesServiceClient       challengeservicev1.ChallengesServiceClient
	}

	service struct {
		config                        *Config
		logger                        *slog.Logger
		accountsRepository            accountsrepo.Repository
		accountsNotifications         accountsnotify.Notifications
		credentialPasswordsHashing    credpasshashing.Hashing
		credentialPasswordsRepository credpassrepo.Repository
		channelsEmailRepository       channelsemailrepo.Repository
		channelsTelegramRepository    channelstelegramrepo.Repository
		serviceToken                  string
		challengesServiceClient       challengeservicev1.ChallengesServiceClient
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) passwords.Passwords {
	return &service{
		config:                        config.Config,
		logger:                        config.Logger,
		accountsRepository:            config.AccountsRepository,
		accountsNotifications:         config.AccountsNotifications,
		credentialPasswordsHashing:    config.CredentialPasswordsHashing,
		credentialPasswordsRepository: config.CredentialPasswordsRepository,
		channelsEmailRepository:       config.ChannelsEmailRepository,
		channelsTelegramRepository:    config.ChannelsTelegramRepository,
		serviceToken:                  config.ServiceToken,
		challengesServiceClient:       config.ChallengesServiceClient,
	}
}

const (
	challengeChangePasswordAction = "change_password"
)

// BeginChangePassword starts the password change flow.
func (s *service) BeginChangePassword(
	ctx context.Context,
	accountID uint64,
	currentPassword string,
) (string, error) {
	// Get password
	password, err := s.credentialPasswordsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get password: %w", err)
	}

	// Compare password
	if err := s.credentialPasswordsHashing.Compare(
		ctx,
		password.Hash,
		[]byte(currentPassword),
	); err != nil {
		return "", fmt.Errorf("compare password: %w", passwords.ErrInvalidCredentials)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  accountID,
			"username": account.Username,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Build notification
	notification := &challengeservicev1.CreateChallengeRequest_Notification{
		TemplateId:   s.config.ChallengeChangePassword.NotificationTemplateID,
		Variables:    variables,
		Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{},
	}

	if account.Channels.Email != nil {
		notification.Destinations.Email = &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
			ToEmail: account.Channels.Email.Address,
		}
	}

	if account.Channels.Telegram != nil {
		notification.Destinations.Telegram = &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
			ChatId: account.Channels.Telegram.ChatID,
		}
	}

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		metadata.NewOutgoingContext(
			ctx,
			metadata.New(
				map[string]string{
					"authorization": "Bearer " + s.serviceToken,
				},
			),
		),
		&challengeservicev1.CreateChallengeRequest{
			Action:       challengeChangePasswordAction,
			Resource:     strconv.FormatUint(accountID, 10),
			Payload:      payload,
			Notification: notification,
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeChangePassword.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeChangePassword.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeChangePassword.MaxAttempts.Verify,
				Resend: s.config.ChallengeChangePassword.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteChangePassword completes the password change flow.
func (s *service) CompleteChangePassword(
	ctx context.Context,
	challengeID string,
	newPassword string,
) (*domain.Account, error) {
	// Validate password
	if !regexp.MustCompile(s.config.FormatPassword).MatchString(newPassword) {
		return nil, passwords.ErrInvalidPassword
	}

	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeChangePasswordAction {
		return nil, passwords.ErrInvalidChallenge
	}

	// Deserialize payload
	var accountID uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&accountID,
	); err != nil {
		return nil, fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Generate password hash
	passwordHash, err := s.credentialPasswordsHashing.GenerateHash(
		ctx,
		[]byte(newPassword),
	)
	if err != nil {
		return account, fmt.Errorf("generate password hash: %w", err)
	}

	// Update password
	if err := s.credentialPasswordsRepository.Update(
		ctx,
		accountID,
		credpassrepo.UpdateData{
			Hash:           passwordHash,
			ChangeRequired: new(false),
		},
	); err != nil {
		return account, fmt.Errorf("update password: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.ChangePasswordNotificationTemplateID,
			Variables: map[string]any{
				"id":       account.ID,
				"username": account.Username,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return account, fmt.Errorf("send change password notification: %w", err)
	}

	return account, nil
}

// RestoreUsernamePassword starts the password recovery flow using a username.
func (s *service) RestoreUsernamePassword(
	ctx context.Context,
	username string,
) (*domain.Account, string, error) {
	// Search accounts
	accounts, err := s.accountsRepository.Search(
		ctx,
		accountsrepo.SearchData{
			Filter: accountsrepo.SearchFilterData{
				ID:       []uint64{},
				Username: []string{username},
				Roles:    []string{},
				Status:   []domain.AccountStatus{},
				IsSystem: nil,
			},
		},
	)
	if err != nil {
		return nil, "", fmt.Errorf("search accounts: %w", err)
	}

	var account *domain.Account

	if len(accounts.Items) > 0 {
		account = &accounts.Items[0]
	}

	// Create challenge
	challenge, err := s.createRestorePasswordChallenge(
		ctx,
		username,
		account,
	)
	if err != nil {
		return account, "", fmt.Errorf("create challenge: %w", err)
	}

	return account, challenge.GetId(), nil
}

// RestoreEmailPassword starts the password recovery flow using an email.
func (s *service) RestoreEmailPassword(
	ctx context.Context,
	email string,
) (*domain.Account, string, error) {
	// Search email channel
	channels, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			Address: []string{email},
		},
	)
	if err != nil {
		return nil, "", fmt.Errorf("search email channel: %w", err)
	}

	var account *domain.Account

	if len(channels) > 0 {
		// Get account
		account, err = s.accountsRepository.Get(
			ctx,
			channels[0].AccountID,
		)
		if err != nil {
			return nil, "", fmt.Errorf("get account: %w", err)
		}
	}

	// Create challenge
	challenge, err := s.createRestorePasswordChallenge(
		ctx,
		email,
		account,
	)
	if err != nil {
		return account, "", fmt.Errorf("create challenge: %w", err)
	}

	return account, challenge.GetId(), nil
}

// Helpers

func (s *service) createRestorePasswordChallenge(
	ctx context.Context,
	resource string,
	account *domain.Account,
) (*challengeservicev1.CreateChallengeResponse, error) {
	var (
		payload []byte
		err     error
	)

	// Build notification
	notification := &challengeservicev1.CreateChallengeRequest_Notification{
		TemplateId:   s.config.ChallengeChangePassword.NotificationTemplateID,
		Variables:    nil,
		Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{},
	}

	if account != nil {
		// Build variables
		notification.Variables, err = structpb.NewStruct(
			map[string]any{
				"account":  account.ID,
				"username": account.Username,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("map variables: %w", err)
		}

		// Serialize payload
		payload, err = msgpack.Marshal(account.ID)
		if err != nil {
			return nil, fmt.Errorf("serialize payload: %w", err)
		}

		// Set destinations
		if account.Channels.Email != nil {
			notification.Destinations.Email = &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
				ToEmail: account.Channels.Email.Address,
			}
		}

		if account.Channels.Telegram != nil {
			notification.Destinations.Telegram = &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
				ChatId: account.Channels.Telegram.ChatID,
			}
		}
	}

	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:       challengeChangePasswordAction,
			Resource:     resource,
			Payload:      payload,
			Notification: notification,
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeChangePassword.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeChangePassword.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeChangePassword.MaxAttempts.Verify,
				Resend: s.config.ChallengeChangePassword.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("request: %w", grpc.ParseError(err))
	}

	return challenge, nil
}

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
