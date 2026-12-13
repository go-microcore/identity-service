// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// Account is a user account and its linked credentials, MFA, and channels.
	Account struct {
		ID          uint64
		Username    string
		Roles       []string
		Status      AccountStatus
		IsSystem    bool
		Channels    AccountChannels
		MFA         AccountMFA
		Credentials AccountCredentials
		Updated     time.Time
		Created     time.Time
	}

	// AccountCredentials contains the account password data.
	AccountCredentials struct {
		Password *AccountCredentialPassword
	}

	// AccountCredentialPassword stores the password hash and reset requirement.
	AccountCredentialPassword struct {
		Hash           []byte
		ChangeRequired bool
	}

	// AccountChannels stores the configured communication channels.
	AccountChannels struct {
		Email    *AccountChannelsEmail
		Telegram *AccountChannelsTelegram
	}

	// AccountChannelsEmail stores an email channel for an account.
	AccountChannelsEmail struct {
		Address string
	}

	// AccountChannelsTelegram stores a Telegram channel for an account.
	AccountChannelsTelegram struct {
		ChatID int64
	}

	// AccountMFA stores the available MFA methods for an account.
	AccountMFA struct {
		Authenticator *AccountMFAAuthenticator
		Email         *AccountMFAEmail
		Telegram      *AccountMFATelegram
	}

	// AccountMFAAuthenticator stores TOTP authenticator details for an account.
	AccountMFAAuthenticator struct {
		Secret string
		URL    string
		Status AccountMFAAuthenticatorStatus
	}

	// AccountMFAEmail stores email MFA details for an account.
	AccountMFAEmail struct {
		Address string
	}

	// AccountMFATelegram stores Telegram MFA details for an account.
	AccountMFATelegram struct {
		ChatID int64
	}

	// AccountStatus identifies the account lifecycle state.
	AccountStatus string
	// AccountMFAAuthenticatorStatus identifies the authenticator MFA verification state.
	AccountMFAAuthenticatorStatus string
	// AccountMFAMethod identifies an MFA method available to an account.
	AccountMFAMethod string
	// AccountChannel identifies an account communication channel.
	AccountChannel string

	// AccountAuthMetadata stores browser and device metadata for an auth event.
	AccountAuthMetadata struct {
		IP             string
		Country        string
		Region         string
		City           string
		UserAgent      string
		OsFullName     string
		OsName         string
		OsVersion      string
		Platform       string
		Model          string
		BrowserName    string
		BrowserVersion string
		EngineName     string
		EngineVersion  string
	}
)

const (
	// AccountStatusActive marks the account as active.
	AccountStatusActive AccountStatus = "ACCOUNT_STATUS_ACTIVE"
	// AccountStatusInactive marks the account as inactive.
	AccountStatusInactive AccountStatus = "ACCOUNT_STATUS_INACTIVE"
	// AccountStatusDeleted marks the account as deleted.
	AccountStatusDeleted AccountStatus = "ACCOUNT_STATUS_DELETED"

	// AccountAuthenticatorMFAStatusPending indicates the authenticator MFA is not yet verified.
	AccountAuthenticatorMFAStatusPending AccountMFAAuthenticatorStatus = "ACCOUNT_MFA_AUTHENTICATOR_STATUS_PENDING"
	// AccountAuthenticatorMFAStatusVerified indicates the authenticator MFA has been verified.
	AccountAuthenticatorMFAStatusVerified AccountMFAAuthenticatorStatus = "ACCOUNT_MFA_AUTHENTICATOR_STATUS_VERIFIED"

	// AccountMFAMethodAuthenticator indicates the authenticator MFA method.
	AccountMFAMethodAuthenticator AccountMFAMethod = "ACCOUNT_MFA_METHOD_AUTHENTICATOR"
	// AccountMFAMethodEmail indicates the email MFA method.
	AccountMFAMethodEmail AccountMFAMethod = "ACCOUNT_MFA_METHOD_EMAIL"
	// AccountMFAMethodTelegram indicates the Telegram MFA method.
	AccountMFAMethodTelegram AccountMFAMethod = "ACCOUNT_MFA_METHOD_TELEGRAM"

	// AccountChannelEmail indicates the email communication channel.
	AccountChannelEmail AccountChannel = "ACCOUNT_CHANNEL_EMAIL"
	// AccountChannelTelegram indicates the Telegram communication channel.
	AccountChannelTelegram AccountChannel = "ACCOUNT_CHANNEL_TELEGRAM"
)

// GetMFAMethods returns the MFA methods currently enabled for the account.
func (a *Account) GetMFAMethods() []AccountMFAMethod {
	mfa := []AccountMFAMethod{}

	if a.MFA.Authenticator != nil && a.MFA.Authenticator.Status == AccountAuthenticatorMFAStatusVerified {
		mfa = append(mfa, AccountMFAMethodAuthenticator)
	}

	if a.MFA.Email != nil {
		mfa = append(mfa, AccountMFAMethodEmail)
	}

	if a.MFA.Telegram != nil {
		mfa = append(mfa, AccountMFAMethodTelegram)
	}

	return mfa
}

// GetChannels returns the communication channels currently configured for the account.
func (a *Account) GetChannels() []AccountChannel {
	channels := []AccountChannel{}

	if a.Channels.Email != nil {
		channels = append(channels, AccountChannelEmail)
	}

	if a.Channels.Telegram != nil {
		channels = append(channels, AccountChannelTelegram)
	}

	return channels
}
