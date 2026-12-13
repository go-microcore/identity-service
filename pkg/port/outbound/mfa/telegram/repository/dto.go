// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

type (
	// CreateData contains data to create a Telegram MFA record.
	CreateData struct {
		AccountID uint64
		ChatID    int64
	}

	// SearchData contains filters for searching Telegram MFA records.
	SearchData struct {
		AccountID []uint64
		ChatID    []int64
	}

	// UpdateData contains fields for updating a Telegram MFA record.
	UpdateData struct {
		ChatID *int64
	}
)
