// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup/strategy"
	accountsnotify "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepo "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	credpasshashing "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credpassrepo "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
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
		Strategy                      strategy.Strategy
		AccountsRepository            accountsrepo.Repository
		AccountsNotifications         accountsnotify.Notifications
		CredentialPasswordsHashing    credpasshashing.Hashing
		CredentialPasswordsRepository credpassrepo.Repository
		ServiceToken                  string
		ChallengesServiceClient       challengeservicev1.ChallengesServiceClient
	}

	service struct {
		config                        *Config
		logger                        *slog.Logger
		strategy                      strategy.Strategy
		accountsRepository            accountsrepo.Repository
		accountsNotifications         accountsnotify.Notifications
		credentialPasswordsHashing    credpasshashing.Hashing
		credentialPasswordsRepository credpassrepo.Repository
		serviceToken                  string
		challengesServiceClient       challengeservicev1.ChallengesServiceClient
	}
)

const (
	challengeAction = "signup"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) signup.Signup {
	return &service{
		config:                        config.Config,
		logger:                        config.Logger,
		strategy:                      config.Strategy,
		accountsRepository:            config.AccountsRepository,
		accountsNotifications:         config.AccountsNotifications,
		credentialPasswordsHashing:    config.CredentialPasswordsHashing,
		credentialPasswordsRepository: config.CredentialPasswordsRepository,
		serviceToken:                  config.ServiceToken,
		challengesServiceClient:       config.ChallengesServiceClient,
	}
}

// BeginSignup starts the signup flow and creates a challenge for validation.
func (s *service) BeginSignup(
	ctx context.Context,
	data signup.BeginSignupData,
) (string, error) {
	data.Username = strings.ToLower(data.Username)

	// Validate username
	if !regexp.MustCompile(s.config.Format.Username).MatchString(data.Username) {
		return "", signup.ErrInvalidUsername
	}

	// Validate password
	if !regexp.MustCompile(s.config.Format.Password).MatchString(data.Password) {
		return "", signup.ErrInvalidPassword
	}

	// Check username exists
	accounts, err := s.accountsRepository.Search(
		ctx,
		accountsrepo.SearchData{
			Filter: accountsrepo.SearchFilterData{
				ID:       []uint64{},
				Username: []string{data.Username},
				Roles:    []string{},
				Status:   []domain.AccountStatus{},
				IsSystem: nil,
			},
		},
	)
	if err != nil {
		return "", fmt.Errorf("search username: %w", err)
	}

	if len(accounts.Items) > 0 {
		return "", signup.ErrUsernameAlreadyExists
	}

	// Validate and normalize channel
	if err := s.strategy.ValidateAndNormalizeChannel(
		ctx,
		&data.Channel,
	); err != nil {
		return "", fmt.Errorf("validate and normalize channel: %w", err)
	}

	// Build variables
	variables, err := structpb.NewStruct(
		map[string]any{
			"username": data.Username,
		},
	)
	if err != nil {
		return "", fmt.Errorf("map variables: %w", err)
	}

	// Build notification
	notification := &challengeservicev1.CreateChallengeRequest_Notification{
		TemplateId:   s.config.Challenge.NotificationTemplateID,
		Variables:    variables,
		Destinations: &challengeservicev1.CreateChallengeRequest_Notification_Destinations{},
	}

	// Set notification destinations
	if err := s.strategy.SetNotificationDestinations(
		ctx,
		data.Channel,
		notification.GetDestinations(),
	); err != nil {
		return "", fmt.Errorf("set notification destinations: %w", err)
	}

	// Serialize payload
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("serialize payload: %w", err)
	}

	// Create resource
	resource := strings.Join(
		[]string{
			data.Username,
			s.strategy.GetIdempotencyKey(
				ctx,
				&data.Channel,
			),
		},
		"/",
	)

	// Create challenge
	challenge, err := s.challengesServiceClient.CreateChallenge(
		s.newOutgoingContext(ctx),
		&challengeservicev1.CreateChallengeRequest{
			Action:       challengeAction,
			Resource:     resource,
			Payload:      payload,
			Notification: notification,
			Ttl: &challengeservicev1.CreateChallengeRequest_Ttl{
				Challenge: durationpb.New(s.config.Challenge.TTL.Pending),
				Confirmed: durationpb.New(s.config.Challenge.TTL.Confirmed),
			},
			MaxAttempts: &challengeservicev1.CreateChallengeRequest_MaxAttempts{
				Verify: s.config.Challenge.MaxAttempts.Verify,
				Resend: s.config.Challenge.MaxAttempts.Resend,
			},
			Idempotency: true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("create challenge: %w", grpc.ParseError(err))
	}

	return challenge.GetId(), nil
}

// CompleteSignup completes a signup challenge and creates the account.
func (s *service) CompleteSignup(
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

	if challenge.GetAction() != challengeAction {
		return signup.ErrInvalidChallenge
	}

	// Deserialize payload
	payload := &signup.BeginSignupData{}
	if err := msgpack.Unmarshal(
		challenge.GetPayload(),
		payload,
	); err != nil {
		return fmt.Errorf("deserialize payload: %w", err)
	}

	// Check username exists
	accounts, err := s.accountsRepository.Search(
		ctx,
		accountsrepo.SearchData{
			Filter: accountsrepo.SearchFilterData{
				ID:       []uint64{},
				Username: []string{payload.Username},
				Roles:    []string{},
				Status:   []domain.AccountStatus{},
				IsSystem: nil,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("search username: %w", err)
	}

	if len(accounts.Items) > 0 {
		return signup.ErrUsernameAlreadyExists
	}

	// Validate and normalize channel
	if err := s.strategy.ValidateAndNormalizeChannel(
		ctx,
		&payload.Channel,
	); err != nil {
		return fmt.Errorf("validate and normalize channel: %w", err)
	}

	// Generate password hash
	passwordHash, err := s.credentialPasswordsHashing.GenerateHash(
		ctx,
		[]byte(payload.Password),
	)
	if err != nil {
		return fmt.Errorf("generate password hash: %w", err)
	}

	// Create account
	account, err := s.accountsRepository.Create(
		ctx,
		accountsrepo.CreateData{
			Username: payload.Username,
			Roles:    s.config.Roles,
			Status:   domain.AccountStatusActive,
			IsSystem: false,
		},
	)
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}

	// Create password credential
	if _, err := s.credentialPasswordsRepository.Create(
		ctx,
		credpassrepo.CreateData{
			AccountID:      account.ID,
			Hash:           passwordHash,
			ChangeRequired: false,
		},
	); err != nil {
		return fmt.Errorf("create password credential: %w", err)
	}

	// Create channel
	if err := s.strategy.CreateChannel(
		ctx,
		account.ID,
		payload.Channel,
	); err != nil {
		return fmt.Errorf("create channel: %w", err)
	}

	// Get account
	acc, err := s.accountsRepository.Get(
		ctx,
		account.ID,
	)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Send notification
	if err := s.accountsNotifications.Send(
		ctx,
		acc,
		accountsnotify.SendData{
			TemplateID: s.config.CompleteNotificationTemplateID,
			Variables: map[string]any{
				"id":        acc.ID,
				"username":  acc.Username,
				"status":    string(acc.Status),
				"is_system": acc.IsSystem,
			},
			Scheduled: time.Now(),
		},
	); err != nil {
		return fmt.Errorf("send signup notification: %w", err)
	}

	return nil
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
