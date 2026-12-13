// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

type (
	// CreateData contains the fields required to create an email MFA record.
	CreateData struct {
		AccountID uint64
		Address   string
	}

	// SearchData contains the filters used to query email MFA records.
	SearchData struct {
		AccountID []uint64
		Address   []string
	}

	// UpdateData contains the fields allowed to update an email MFA record.
	UpdateData struct {
		Address *string
	}
)
