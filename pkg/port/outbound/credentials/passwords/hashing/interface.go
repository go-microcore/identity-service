// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package hashing

import (
	"context"
)

type (
	// Hashing defines the credentials hashing contract.
	Hashing interface {
		GenerateHash(
			ctx context.Context,
			password []byte,
		) ([]byte, error)

		Compare(
			ctx context.Context,
			hash []byte,
			password []byte,
		) error
	}
)
