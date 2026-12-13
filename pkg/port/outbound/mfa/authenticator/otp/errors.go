// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package otp

import (
	"go.microcore.dev/runtime/errors"
)

// ErrInvalidToken is returned when the provided authentication or verification token is malformed or expired.
var ErrInvalidToken = errors.New(
	errors.ErrValidation,
	"invalid token",
	"INVALID_TOKEN",
)
