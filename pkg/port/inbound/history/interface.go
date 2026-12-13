// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package history

import (
	"context"
)

type (
	// History defines the history service contract.
	History interface {
		GetAccountHistory(
			ctx context.Context,
			accountID uint64,
			pagination GetAccountHistoryPaginationData,
		) (*GetAccountHistoryResult, error)
	}
)
