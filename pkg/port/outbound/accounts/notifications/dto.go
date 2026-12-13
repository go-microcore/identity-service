// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package notifications

import (
	"time"
)

type (
	// SendData contains the notification payload sent to an account channel.
	SendData struct {
		TemplateID string
		Variables  map[string]any
		Scheduled  time.Time
	}
)
