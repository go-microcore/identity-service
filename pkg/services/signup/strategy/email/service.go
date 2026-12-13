// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package email

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"

	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup/strategy"
	channelsrepo "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	"go.microcore.dev/runtime/errors"
)

type (
	// ServiceConfig provides accounts service configuration.
	ServiceConfig struct {
		Logger             *slog.Logger
		ChannelsRepository channelsrepo.Repository
	}

	service struct {
		logger             *slog.Logger
		channelsRepository channelsrepo.Repository
	}
)

var (
	// ErrInvalidEmail indicates the supplied email address is invalid.
	ErrInvalidEmail = errors.New(
		errors.ErrValidation,
		"invalid email",
		"INVALID_EMAIL",
	)

	// ErrEmailAlreadyExists indicates the email is already taken.
	ErrEmailAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"email already exists",
		"EMAIL_ALREADY_EXISTS",
	)
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) strategy.Strategy {
	return &service{
		logger:             config.Logger,
		channelsRepository: config.ChannelsRepository,
	}
}

func (s *service) ValidateAndNormalizeChannel(
	ctx context.Context,
	channel *signup.SignupChannel,
) error {
	if channel.Email == nil {
		return ErrInvalidEmail
	}

	channel.Email.Address = strings.ToLower(channel.Email.Address)

	if _, err := mail.ParseAddress(channel.Email.Address); err != nil {
		return ErrInvalidEmail
	}

	// Check email exists
	emails, err := s.channelsRepository.Search(
		ctx,
		channelsrepo.SearchData{
			Address: []string{channel.Email.Address},
		},
	)
	if err != nil {
		return fmt.Errorf("search email: %w", err)
	}

	if len(emails) > 0 {
		return ErrEmailAlreadyExists
	}

	return nil
}

func (s *service) GetIdempotencyKey(
	ctx context.Context,
	channel *signup.SignupChannel,
) string {
	return channel.Email.Address
}

func (s *service) SetNotificationDestinations(
	ctx context.Context,
	channel signup.SignupChannel,
	destinations *challengeservicev1.CreateChallengeRequest_Notification_Destinations,
) error {
	if channel.Email == nil {
		return ErrInvalidEmail
	}

	destinations.Email = &challengeservicev1.CreateChallengeRequest_Notification_Destinations_Email{
		ToEmail: channel.Email.Address,
	}

	return nil
}

func (s *service) CreateChannel(
	ctx context.Context,
	accountID uint64,
	channel signup.SignupChannel,
) error {
	if channel.Email == nil {
		return ErrInvalidEmail
	}

	if _, err := s.channelsRepository.Create(
		ctx,
		channelsrepo.CreateData{
			AccountID: accountID,
			Address:   channel.Email.Address,
		},
	); err != nil {
		return fmt.Errorf("create email channel: %w", err)
	}

	return nil
}
