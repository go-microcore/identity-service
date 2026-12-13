// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/identity-service/pkg/domain"
)

type (
	// Data

	// CreateData contains the fields required to create an account record.
	CreateData struct {
		Username string
		Roles    []string
		Status   domain.AccountStatus
		IsSystem bool
	}

	// SearchData defines the filters and pagination options used to search for accounts.
	SearchData struct {
		Filter     SearchFilterData
		Pagination SearchPaginationData
	}

	// SearchFilterData defines the filters used to narrow down accounts search results.
	SearchFilterData struct {
		ID       []uint64
		Username []string
		Roles    []string
		Status   []domain.AccountStatus
		IsSystem *bool
	}

	// SearchPaginationData defines the pagination and sorting options for accounts search results.
	SearchPaginationData struct {
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
	}

	// UpdateData contains the fields allowed to update an account record.
	UpdateData struct {
		Username *string
		Roles    []string
		Status   *domain.AccountStatus
		IsSystem *bool
	}

	// Results

	// SearchResult contains the accounts matching the search criteria and the pagination metadata.
	SearchResult struct {
		Items      []domain.Account
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
		Total      uint64
	}
)

const (
	paginationPage   = 1
	paginationLimit  = 20
	paginationSortBy = 100
)

// Normalize applies default values and enforces pagination limits.
func (p *SearchPaginationData) Normalize() {
	if p.Page < paginationPage {
		p.Page = paginationPage
	}

	if p.Limit < paginationLimit {
		p.Limit = paginationLimit
	}

	if p.Limit > paginationSortBy {
		p.Limit = paginationSortBy
	}

	if p.SortBy == "" {
		p.SortBy = "created"
	}
}
