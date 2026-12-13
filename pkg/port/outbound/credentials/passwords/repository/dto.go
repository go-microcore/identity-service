// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

type (
	// CreateData contains the fields required to create a password credential record.
	CreateData struct {
		AccountID      uint64
		Hash           []byte
		ChangeRequired bool
	}

	// SearchData contains the filters used to query password credential records.
	SearchData struct {
		AccountID []uint64
	}

	// UpdateData contains the fields allowed to update a password credential record.
	UpdateData struct {
		Hash           []byte
		ChangeRequired *bool
	}
)
