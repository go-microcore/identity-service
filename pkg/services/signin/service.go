// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"
	authservicev1 "go.microcore.dev/auth-contract/gen/microcore/auth/service/v1"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/signin"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthotp "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
	"go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

type (
	// ServiceConfig provides accounts service configuration.
	ServiceConfig struct {
		Config                        *Config
		Logger                        *slog.Logger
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

	service struct {
		config                        *Config
		logger                        *slog.Logger
		accountsRepository            accountsrepo.Repository
		accountsNotifications         accountsnotify.Notifications
		channelsEmailRepository       channelsemailrepo.Repository
		credentialPasswordsHashing    credpasshashing.Hashing
		credentialPasswordsRepository credpassrepo.Repository
		mfaAuthenticatorOTP           mfaauthotp.Adapter
		serviceToken                  string
		challengesServiceClient       challengeservicev1.ChallengesServiceClient
		authTokensServiceClient       authservicev1.TokensServiceClient
	}

	signinMethod string

	issueTokensParams struct {
		Account      *domain.Account
		Device       string
		AuthMetadata *domain.AccountAuthMetadata
		MFARequired  bool
		Method       signinMethod
	}
)

const (
	challengeSigninEmailAction = "signin_email"
	challengeEmailMFAAction    = "email_mfa"
	challengeTelegramMFAAction = "telegram_mfa"

	signinMethodPassword         signinMethod = "SIGNIN_METHOD_PASSWORD"
	signinMethodEmail            signinMethod = "SIGNIN_METHOD_EMAIL"
	signinMethodMFAAuthenticator signinMethod = "SIGNIN_METHOD_MFA_AUTHENTICATOR"
	signinMethodMFAEmail         signinMethod = "SIGNIN_METHOD_MFA_EMAIL"
	signinMethodMFATelegram      signinMethod = "SIGNIN_METHOD_MFA_TELEGRAM"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) signin.Signin {
	return &service{
		config:                        config.Config,
		logger:                        config.Logger,
		accountsRepository:            config.AccountsRepository,
		accountsNotifications:         config.AccountsNotifications,
		channelsEmailRepository:       config.ChannelsEmailRepository,
		credentialPasswordsHashing:    config.CredentialPasswordsHashing,
		credentialPasswordsRepository: config.CredentialPasswordsRepository,
		mfaAuthenticatorOTP:           config.MFAAuthenticatorOTP,
		serviceToken:                  config.ServiceToken,
		challengesServiceClient:       config.ChallengesServiceClient,
		authTokensServiceClient:       config.AuthTokensServiceClient,
	}
}

func (s *service) PasswordSignin(
	ctx context.Context,
	data signin.PasswordSigninData,
) (*signin.SigninResult, uint64, error) {
	data.Username = strings.ToLower(data.Username)
	data.Device = strings.ToLower(data.Device)

	// Search account
	accounts, err := s.accountsRepository.Search(
		ctx,
		accountsrepo.SearchData{
			Filter: accountsrepo.SearchFilterData{
				ID:       []uint64{},
				Username: []string{data.Username},
				Roles:    []string{},
				Status:   []domain.AccountStatus{domain.AccountStatusActive},
				IsSystem: nil,
			},
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search accounts: %w", err)
	}

	if len(accounts.Items) == 0 {
		return nil, 0, signin.ErrInvalidCredentials
	}

	account := accounts.Items[0]

	// Change password required
	if account.Credentials.Password.ChangeRequired {
		return nil, account.ID, signin.ErrPasswordChangeRequired
	}

	// Get password
	password, err := s.credentialPasswordsRepository.Get(
		ctx,
		account.ID,
	)
	if err != nil {
		return nil, account.ID, fmt.Errorf("get password: %w", err)
	}

	// Compare password
	if err := s.credentialPasswordsHashing.Compare(
		ctx,
		password.Hash,
		[]byte(data.Password),
	); err != nil {
		return nil, account.ID, fmt.Errorf("compare password: %w", signin.ErrInvalidCredentials)
	}

	// Issue tokens
	res, err := s.issueTokens(
		ctx,
		issueTokensParams{
			Account:      &account,
			Device:       data.Device,
			AuthMetadata: &data.Metadata,
			MFARequired:  len(account.GetMFAMethods()) > 0,
			Method:       signinMethodPassword,
		},
	)
	if err != nil {
		return nil, account.ID, fmt.Errorf("issue tokens: %w", err)
	}

	return res, account.ID, nil
}

func (s *service) BeginEmailSignin(
	ctx context.Context,
	data signin.EmailSigninData,
) (string, uint64, error) {
	data.Email = strings.ToLower(data.Email)
	data.Device = strings.ToLower(data.Device)

	// Search email channel
	channels, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			Address: []string{data.Email},
		},
	)
	if err != nil {
		return "", 0, fmt.Errorf("search email channel: %w", err)
	}

	// Build notification
	notification := &challengeservicev1.CreateChallengeRequest_Notification{
		TemplateId:   s.config.ChallengeSigninEmail.NotificationTemplateID,
		Variables:    nil,
		Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{},
	}

	var accountID uint64

	if len(channels) > 0 {
		// Get account
		account, err := s.accountsRepository.Get(
			ctx,
			channels[0].AccountID,
		)
		if err != nil {
			return "", 0, fmt.Errorf("get account: %w", err)
		}

		accountID = account.ID

		// Check status
		if account.Status != domain.AccountStatusActive {
			return "", accountID, signin.ErrAccountInactive
		}

		// Check second factor
		mfa := account.GetMFAMethods()
		if len(mfa) == 1 && mfa[0] == domain.AccountMFAMethodEmail {
			return "", accountID, signin.ErrSigninMethodIncompatible
		}

		notification.Variables, err = structpb.NewStruct(
			map[string]any{
				"account":  account.ID,
				"username": account.Username,
				"device":   data.Device,
			},
		)
		if err != nil {
			return "", accountID, fmt.Errorf("map variables: %w", err)
		}

		// Set email destination
		notification.Destinations.Email = &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
			ToEmail: data.Email,
		}
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", accountID, fmt.Errorf("serialize payload: %w", err)
	}

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:       challengeSigninEmailAction,
			Resource:     data.Email,
			Payload:      payload,
			Notification: notification,
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeSigninEmail.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeSigninEmail.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeSigninEmail.MaxAttempts.Verify,
				Resend: s.config.ChallengeSigninEmail.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", accountID, fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), accountID, nil
}

func (s *service) CompleteEmailSignin(
	ctx context.Context,
	challengeID string,
) (*signin.SigninResult, uint64, error) {
	// Consume challenge
	challenge, err := s.challengesServiceClient.ConsumeChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.ConsumeChallengeRequest{
			Id: challengeID,
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("consume challenge: %w", grpc.ParseError(err))
	}

	if challenge.GetAction() != challengeSigninEmailAction {
		return nil, 0, signin.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &signin.EmailSigninData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return nil, 0, fmt.Errorf("deserialize payload: %w", err)
	}

	// Search channels
	channels, err := s.channelsEmailRepository.Search(
		ctx,
		channelsemailrepo.SearchData{
			Address: []string{payload.Email},
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search email channels: %w", err)
	}

	if len(channels) == 0 {
		return nil, 0, signin.ErrChannelNotFound
	}

	channel := channels[0]

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		channel.AccountID,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("get account: %w", err)
	}

	// Check account status
	if account.Status != domain.AccountStatusActive {
		return nil, account.ID, signin.ErrAccountInactive
	}

	// Issue tokens
	res, err := s.issueTokens(
		ctx,
		issueTokensParams{
			Account:      account,
			Device:       payload.Device,
			AuthMetadata: &payload.Metadata,
			MFARequired:  len(account.GetMFAMethods()) != 0,
			Method:       signinMethodEmail,
		},
	)
	if err != nil {
		return nil, account.ID, fmt.Errorf("issue tokens: %w", err)
	}

	return res, account.ID, nil
}

func (s *service) CompleteAuthenticatorMFA(
	ctx context.Context,
	data signin.AuthenticatorMFAData,
) (*signin.SigninResult, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Check account status
	if account.Status != domain.AccountStatusActive {
		return nil, signin.ErrAccountInactive
	}

	// Check authenticator MFA
	if !slices.Contains(
		account.GetMFAMethods(),
		domain.AccountMFAMethodAuthenticator,
	) {
		return nil, signin.ErrSigninMethodIncompatible
	}

	// Validate code
	if err := s.mfaAuthenticatorOTP.Validate(
		data.Code,
		account.MFA.Authenticator.Secret,
	); err != nil {
		return nil, fmt.Errorf("validate authenticator code: %w", signin.ErrInvalidCredentials)
	}

	// Issue tokens
	res, err := s.issueTokens(
		ctx,
		issueTokensParams{
			Account:      account,
			Device:       data.Device,
			AuthMetadata: &data.Metadata,
			MFARequired:  false,
			Method:       signinMethodMFAAuthenticator,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue tokens: %w", err)
	}

	return res, nil
}

func (s *service) BeginEmailMFA(
	ctx context.Context,
	data signin.EmailMFAData,
) (string, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check account status
	if account.Status != domain.AccountStatusActive {
		return "", signin.ErrAccountInactive
	}

	// Check second factor
	if !slices.Contains(
		account.GetMFAMethods(),
		domain.AccountMFAMethodEmail,
	) {
		return "", signin.ErrSigninMethodIncompatible
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
			"username": account.Username,
			"device":   data.Device,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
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
			Action:   challengeEmailMFAAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeEmailMFA.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Email: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
						ToEmail: account.MFA.Email.Address,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeEmailMFA.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeEmailMFA.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeEmailMFA.MaxAttempts.Verify,
				Resend: s.config.ChallengeEmailMFA.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

func (s *service) CompleteEmailMFA(
	ctx context.Context,
	challengeID string,
) (*signin.SigninResult, error) {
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

	if challenge.GetAction() != challengeEmailMFAAction {
		return nil, signin.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &signin.EmailMFAData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return nil, fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload.AccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Check account status
	if account.Status != domain.AccountStatusActive {
		return nil, signin.ErrAccountInactive
	}

	// Check second factor
	if !slices.Contains(
		account.GetMFAMethods(),
		domain.AccountMFAMethodEmail,
	) {
		return nil, signin.ErrSigninMethodIncompatible
	}

	// Issue tokens
	res, err := s.issueTokens(
		ctx,
		issueTokensParams{
			Account:      account,
			Device:       payload.Device,
			AuthMetadata: &payload.Metadata,
			MFARequired:  false,
			Method:       signinMethodMFAEmail,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue tokens: %w", err)
	}

	return res, nil
}

func (s *service) BeginTelegramMFA(
	ctx context.Context,
	data signin.TelegramMFAData,
) (string, error) {
	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		data.AccountID,
	)
	if err != nil {
		return "", fmt.Errorf("get account: %w", err)
	}

	// Check account status
	if account.Status != domain.AccountStatusActive {
		return "", signin.ErrAccountInactive
	}

	// Check second factor
	if !slices.Contains(
		account.GetMFAMethods(),
		domain.AccountMFAMethodTelegram,
	) {
		return "", signin.ErrSigninMethodIncompatible
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"account":  account.ID,
			"username": account.Username,
			"device":   data.Device,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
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
			Action:   challengeTelegramMFAAction,
			Resource: resource,
			Payload:  payload,
			Notification: &challengeservicev1.CreateChallengeRequest_Notification{
				TemplateId: s.config.ChallengeTelegramMFA.NotificationTemplateID,
				Variables:  variables,
				Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{
					Telegram: &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Telegram{
						ChatId: account.MFA.Telegram.ChatID,
					},
				},
			},
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.ChallengeTelegramMFA.TTL.Pending),
				Confirmed: durationpb.New(s.config.ChallengeTelegramMFA.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.ChallengeTelegramMFA.MaxAttempts.Verify,
				Resend: s.config.ChallengeTelegramMFA.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

func (s *service) CompleteTelegramMFA(
	ctx context.Context,
	challengeID string,
) (*signin.SigninResult, error) {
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

	if challenge.GetAction() != challengeTelegramMFAAction {
		return nil, signin.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &signin.TelegramMFAData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return nil, fmt.Errorf("deserialize payload: %w", err)
	}

	// Get account
	account, err := s.accountsRepository.Get(
		ctx,
		payload.AccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Check account status
	if account.Status != domain.AccountStatusActive {
		return nil, signin.ErrAccountInactive
	}

	// Check second factor
	if !slices.Contains(
		account.GetMFAMethods(),
		domain.AccountMFAMethodTelegram,
	) {
		return nil, signin.ErrSigninMethodIncompatible
	}

	// Issue tokens
	res, err := s.issueTokens(
		ctx,
		issueTokensParams{
			Account:      account,
			Device:       payload.Device,
			AuthMetadata: &payload.Metadata,
			MFARequired:  false,
			Method:       signinMethodMFATelegram,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue tokens: %w", err)
	}

	return res, nil
}

// Helpers

func (s *service) getAccountAuthMetadataLocation(
	authMetadata *domain.AccountAuthMetadata,
) []string {
	location := []string{}

	if authMetadata.Country != "" {
		location = append(location, authMetadata.Country)
	}

	if authMetadata.Region != "" {
		location = append(location, authMetadata.Region)
	}

	if authMetadata.City != "" {
		location = append(location, authMetadata.City)
	}

	return location
}

func (s *service) issueTokens(
	ctx context.Context,
	params issueTokensParams,
) (*signin.SigninResult, error) {
	var (
		sessionMd *authservicev1.SessionMetadata
		location  string
		ipAddr    string
	)

	if params.AuthMetadata != nil {
		location = strings.Join(s.getAccountAuthMetadataLocation(params.AuthMetadata), " / ")
		ipAddr = params.AuthMetadata.IP
		sessionMd = &authservicev1.SessionMetadata{
			Location:       location,
			Ip:             ipAddr,
			UserAgent:      params.AuthMetadata.UserAgent,
			OsFullName:     params.AuthMetadata.OsFullName,
			OsName:         params.AuthMetadata.OsName,
			OsVersion:      params.AuthMetadata.OsVersion,
			Platform:       params.AuthMetadata.Platform,
			Model:          params.AuthMetadata.Model,
			BrowserName:    params.AuthMetadata.BrowserName,
			BrowserVersion: params.AuthMetadata.BrowserVersion,
			EngineName:     params.AuthMetadata.EngineName,
			EngineVersion:  params.AuthMetadata.EngineVersion,
		}
	}

	// Issue tokens
	tokens, err := s.authTokensServiceClient.IssueTokens(
		s.newOutgoingContext(ctx),
		&authservicev1.IssueTokensRequest{
			AccountId:   params.Account.ID,
			Roles:       params.Account.Roles,
			MfaRequired: params.MFARequired,
			Device:      params.Device,
			Metadata:    sessionMd,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue tokens: %w", grpc.ParseError(err))
	}

	// Send notification
	var notificationTemplateID string
	if params.MFARequired {
		notificationTemplateID = s.config.VerificationNotificationTemplateID
	} else {
		notificationTemplateID = s.config.CompleteNotificationTemplateID
	}

	now := time.Now()

	if err := s.accountsNotifications.Send(
		ctx,
		params.Account,
		accountsnotify.SendData{
			TemplateID: notificationTemplateID,
			Variables: map[string]any{
				"method":       string(params.Method),
				"id":           params.Account.ID,
				"username":     params.Account.Username,
				"status":       string(params.Account.Status),
				"is_system":    params.Account.IsSystem,
				"device":       params.Device,
				"mfa_required": params.MFARequired,
				"location":     location,
				"ip":           ipAddr,
				"created":      now.Format("02.01.2006 15:04:05"),
			},
			Scheduled: now,
		},
	); err != nil {
		return nil, fmt.Errorf("send signin notification: %w", err)
	}

	return &signin.SigninResult{
		Tokens: signin.SigninResultTokens{
			Access:  tokens.GetAccess(),
			Refresh: tokens.GetRefresh(),
		},
		MFA: signin.SigninResultMFA{
			Required: params.MFARequired,
			Methods:  params.Account.GetMFAMethods(),
		},
	}, nil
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
