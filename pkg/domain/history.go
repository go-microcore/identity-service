// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// History is a account history record.
	History struct {
		ID        uuid.UUID
		Created   time.Time
		Service   string
		Namespace string
		Resource  string
		Action    string
		Metadata  map[string]any
		Status    HistoryStatus
		Details   map[string]any
		Client    map[string]any
	}

	// HistoryStatus identifies the outcome of the audited operation.
	HistoryStatus string
)

const (
	// HistoryStatusSuccess indicates the operation completed successfully.
	HistoryStatusSuccess HistoryStatus = "HISTORY_STATUS_SUCCESS"
	// HistoryStatusError indicates the operation failed.
	HistoryStatusError HistoryStatus = "HISTORY_STATUS_ERROR"
)
