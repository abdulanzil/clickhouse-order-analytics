package analytics

import "errors"

var (
	errInvalidEvent     = errors.New("productId, category, positive quantity and positive amountMinor are required")
	errInvalidOrderID   = errors.New("orderId must be a valid UUID")
	errInvalidTimeRange = errors.New("from and to must be RFC3339 timestamps")
)
