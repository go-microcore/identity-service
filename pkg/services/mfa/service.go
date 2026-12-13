// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/mfa"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthenticatorotp "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
	mfaauthenticatorrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/repository"
	mfaemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/email/repository"
	mfatelegramrepo "go.microcore.dev/identity-service/pkg/port/outbound/mfa/telegram/repository"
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
		MFAAuthenticatorRepository    mfaauthenticatorrepo.Repository
		MFAAuthenticatorOTP           mfaauthenticatorotp.Adapter
		MFAEmailRepository            mfaemailrepo.Repository
		MFATelegramRepository         mfatelegramrepo.Repository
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
		mfaAuthenticatorRepository    mfaauthenticatorrepo.Repository
		mfaAuthenticatorOTP           mfaauthenticatorotp.Adapter
		mfaEmailRepository            mfaemailrepo.Repository
		mfaTelegramRepository         mfatelegramrepo.Repository
		serviceToken                  string
		challengesServiceClient       challengeservicev1.ChallengesServiceClient
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) mfa.MFA {
	return &service{
		config:                        config.Config,
		logger:                        config.Logger,
		accountsRepository:            config.AccountsRepository,
		accountsNotifications:         config.AccountsNotifications,
		credentialPasswordsHashing:    config.CredentialPasswordsHashing,
		credentialPasswordsRepository: config.CredentialPasswordsRepository,
		channelsEmailRepository:       config.ChannelsEmailRepository,
		channelsTelegramRepository:    config.ChannelsTelegramRepository,
		mfaAuthenticatorRepository:    config.MFAAuthenticatorRepository,
		mfaAuthenticatorOTP:           config.MFAAuthenticatorOTP,
		mfaEmailRepository:            config.MFAEmailRepository,
		mfaTelegramRepository:         config.MFATelegramRepository,
		serviceToken:                  config.ServiceToken,
		challengesServiceClient:       config.ChallengesServiceClient,
	}
}

const (
	// Email
	challengeCreateEmailMFAAction = "create_email_mfa"
	challengeDeleteEmailMFAAction = "delete_email_mfa"
	// Telegram
	challengeCreateTelegramMFAAction = "create_telegram_mfa"
	challengeDeleteTelegramMFAAction = "delete_telegram_mfa"
)

// BeginCreateAuthenticator starts an authenticator MFA setup flow.
func (s *service) BeginCreateAuthenticator(
	ctx context.Context,
	accountID uint64,
	currentPassword string,
) (*mfa.BeginCreateAuthenticatorResult, error) {
	// Get password
	password, err := s.credentialPasswordsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get password: %w", err)
	}

	// Compare password
	if err := s.credentialPasswordsHashing.Compare(
		ctx,
		password.Hash,
		[]byte(currentPassword),
	); err != nil {
		return nil, fmt.Errorf("compare password: %w", mfa.ErrInvalidCredentials)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Authenticator != nil {
		return nil, mfa.ErrMFAAlreadyExists
	}

	// Generate otp
	otp, err := s.mfaAuthenticatorOTP.Generate(
		ctx,
		account.Username,
	)
	if err != nil {
		return nil, fmt.Errorf("generate secret: %w", err)
	}

	// Create mfa
	if _, err := s.mfaAuthenticatorRepository.Create(
		ctx,
		mfaauthenticatorrepo.CreateData{
			AccountID: account.ID,
			Secret:    otp.Secret,
			URL:       otp.URL,
			Status:    domain.AccountAuthenticatorMFAStatusPending,
		},
	); err != nil {
		return nil, fmt.Errorf("create mfa: %w", err)
	}

	return &mfa.BeginCreateAuthenticatorResult{
		Secret: otp.Secret,
		URL:    otp.URL,
	}, nil
}

// CompleteCreateAuthenticator completes the authenticator MFA setup flow.
func (s *service) CompleteCreateAuthenticator(
	ctx context.Context,
	accountID uint64,
	code string,
) error {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Authenticator == nil {
		return mfa.ErrMFANotFound
	}

	// Check mfa status
	if account.MFA.Authenticator.Status != domain.AccountAuthenticatorMFAStatusPending {
		return mfa.ErrMFAAlreadyExists
	}

	// Validate token
	if err := s.mfaAuthenticatorOTP.Validate(
		code,
		account.MFA.Authenticator.Secret,
	); err != nil {
		return fmt.Errorf("validate token: %w", err)
	}

	// Update mfa status
	if err := s.mfaAuthenticatorRepository.Update(
		ctx,
		accountID,
		mfaauthenticatorrepo.UpdateData{
			Secret: nil,
			URL:    nil,
			Status: new(domain.AccountAuthenticatorMFAStatusVerified),
		},
	); err != nil {
		return fmt.Errorf("update mfa status: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteCreateAuthenticatorMFANotificationTemplateID,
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

// DeleteAuthenticator deletes the authenticator MFA after verification.
func (s *service) DeleteAuthenticator(
	ctx context.Context,
	accountID uint64,
	currentPassword string,
	code string,
) error {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Authenticator == nil {
		return mfa.ErrMFANotFound
	}

	// Get password
	password, err := s.credentialPasswordsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return fmt.Errorf("get password: %w", err)
	}

	// Compare password
	if err := s.credentialPasswordsHashing.Compare(
		ctx,
		password.Hash,
		[]byte(currentPassword),
	); err != nil {
		return fmt.Errorf("compare password: %w", mfa.ErrInvalidCredentials)
	}

	// Validate token
	if err := s.mfaAuthenticatorOTP.Validate(
		code,
		account.MFA.Authenticator.Secret,
	); err != nil {
		return fmt.Errorf("validate token: %w", err)
	}

	// Delete mfa
	if err := s.mfaAuthenticatorRepository.Delete(
		ctx,
		accountID,
	); err != nil {
		return fmt.Errorf("delete mfa: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteDeleteAuthenticatorMFANotificationTemplateID,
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

// BeginCreateEmail starts an email MFA setup flow.
func (s *service) BeginCreateEmail(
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
		return "", fmt.Errorf("compare password: %w", mfa.ErrInvalidCredentials)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Email != nil {
		return "", mfa.ErrMFAAlreadyExists
	}

	// Check channel exist
	if account.Channels.Email == nil {
		return "", mfa.ErrChannelNotFound
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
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
			Action:   challengeCreateEmailMFAAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeCreateEmailMFA.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
						ToEmail: account.Channels.Email.Address,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeCreateEmailMFA.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeCreateEmailMFA.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeCreateEmailMFA.MaxAttempts.Verify,
				Resend: s.config.ChallengeCreateEmailMFA.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteCreateEmail completes the email MFA setup flow.
func (s *service) CompleteCreateEmail(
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

	if challenge.GetAction() != challengeCreateEmailMFAAction {
		return mfa.ErrInvalidChallenge
	}

	// Deserialize payload
	var payload uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Email != nil {
		return mfa.ErrMFAAlreadyExists
	}

	// Check channel exist
	if account.Channels.Email == nil {
		return mfa.ErrChannelNotFound
	}

	// Create mfa
	if _, err := s.mfaEmailRepository.Create(
		ctx,
		mfaemailrepo.CreateData{
			AccountID: account.ID,
			Address:   account.Channels.Email.Address,
		},
	); err != nil {
		return fmt.Errorf("create mfa: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteCreateEmailMFANotificationTemplateID,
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

// BeginDeleteEmail starts an email MFA removal flow.
func (s *service) BeginDeleteEmail(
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
		return "", fmt.Errorf("compare password: %w", mfa.ErrInvalidCredentials)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Email == nil {
		return "", mfa.ErrMFANotFound
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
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
			account.MFA.Email.Address,
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeDeleteEmailMFAAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeDeleteEmailMFA.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
						ToEmail: account.MFA.Email.Address,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeDeleteEmailMFA.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeDeleteEmailMFA.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeDeleteEmailMFA.MaxAttempts.Verify,
				Resend: s.config.ChallengeDeleteEmailMFA.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteDeleteEmail completes the email MFA removal flow.
func (s *service) CompleteDeleteEmail(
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

	if challenge.GetAction() != challengeDeleteEmailMFAAction {
		return mfa.ErrInvalidChallenge
	}

	// Deserialize payload
	var payload uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Email == nil {
		return mfa.ErrMFANotFound
	}

	// Delete mfa
	if err := s.mfaEmailRepository.Delete(
		ctx,
		payload,
	); err != nil {
		return fmt.Errorf("delete mfa: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteDeleteEmailMFANotificationTemplateID,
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

// BeginCreateTelegram starts a Telegram MFA setup flow.
func (s *service) BeginCreateTelegram(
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
		return "", fmt.Errorf("compare password: %w", mfa.ErrInvalidCredentials)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Telegram != nil {
		return "", mfa.ErrMFAAlreadyExists
	}

	// Check channel exist
	if account.Channels.Telegram == nil {
		return "", mfa.ErrChannelNotFound
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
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
			Action:   challengeCreateTelegramMFAAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeCreateTelegramMFA.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Telegram: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
						ChatId: account.Channels.Telegram.ChatID,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeCreateTelegramMFA.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeCreateTelegramMFA.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeCreateTelegramMFA.MaxAttempts.Verify,
				Resend: s.config.ChallengeCreateTelegramMFA.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteCreateTelegram completes the Telegram MFA setup flow.
func (s *service) CompleteCreateTelegram(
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

	if challenge.GetAction() != challengeCreateTelegramMFAAction {
		return mfa.ErrInvalidChallenge
	}

	// Deserialize payload
	var payload uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Telegram != nil {
		return mfa.ErrMFAAlreadyExists
	}

	// Check channel exist
	if account.Channels.Telegram == nil {
		return mfa.ErrChannelNotFound
	}

	// Create mfa
	if _, err := s.mfaTelegramRepository.Create(
		ctx,
		mfatelegramrepo.CreateData{
			AccountID: account.ID,
			ChatID:    account.Channels.Telegram.ChatID,
		},
	); err != nil {
		return fmt.Errorf("create mfa: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteCreateTelegramMFANotificationTemplateID,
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

// BeginDeleteTelegram starts a Telegram MFA removal flow.
func (s *service) BeginDeleteTelegram(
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
		return "", fmt.Errorf("compare password: %w", mfa.ErrInvalidCredentials)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		accountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Telegram == nil {
		return "", mfa.ErrMFANotFound
	}

	// Serialize payload
	payload, err := msgpack.Marshal(accountID)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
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
			strconv.FormatInt(account.MFA.Telegram.ChatID, 10),
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:   challengeDeleteTelegramMFAAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeDeleteTelegramMFA.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Telegram: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
						ChatId: account.MFA.Telegram.ChatID,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeDeleteTelegramMFA.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeDeleteTelegramMFA.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeDeleteTelegramMFA.MaxAttempts.Verify,
				Resend: s.config.ChallengeDeleteTelegramMFA.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteDeleteTelegram completes the Telegram MFA removal flow.
func (s *service) CompleteDeleteTelegram(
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

	if challenge.GetAction() != challengeDeleteTelegramMFAAction {
		return mfa.ErrInvalidChallenge
	}

	// Deserialize payload
	var payload uint64
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		&payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Check mfa exist
	if account.MFA.Telegram == nil {
		return mfa.ErrMFANotFound
	}

	// Delete mfa
	if err := s.mfaTelegramRepository.Delete(
		ctx,
		payload,
	); err != nil {
		return fmt.Errorf("delete mfa: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		account,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteDeleteTelegramMFANotificationTemplateID,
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
