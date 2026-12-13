// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"go.microcore.dev/runtime/errors"
)

// ErrChannelNotFound indicates the referenced account channel does not exist.
var ErrChannelNotFound = errors.New(
	errors.ErrNotFound,
	"channel not found",
	"CHANNEL_NOT_FOUND",
)
