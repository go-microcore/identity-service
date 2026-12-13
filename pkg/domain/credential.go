// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// CredentialPassword stores hashed password data for an account.
	CredentialPassword struct {
		AccountID      uint64
		Hash           []byte
		ChangeRequired bool
		Updated        time.Time
		Created        time.Time
	}
)
