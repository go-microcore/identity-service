// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package history

import (
	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Data

	// GetAccountHistoryPaginationData defines the pagination and sorting options for account history results.
	GetAccountHistoryPaginationData struct {
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
	}

	// Results

	// GetAccountHistoryResult contains the account history matching the search criteria and the pagination metadata.
	GetAccountHistoryResult struct {
		Items      []domain.History
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
		Total      uint64
	}
)
