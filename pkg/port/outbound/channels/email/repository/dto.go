// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

type (
	// CreateData contains data to create an email channel record.
	CreateData struct {
		AccountID uint64
		Address   string
	}

	// SearchData contains filters for searching email channels.
	SearchData struct {
		AccountID []uint64
		Address   []string
	}

	// UpdateData contains fields for updating an email channel.
	UpdateData struct {
		Address *string
	}
)
