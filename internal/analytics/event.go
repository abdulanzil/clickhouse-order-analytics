package analytics

import (
	"time"

	"github.com/google/uuid"
)

// OrderEvent is a single raw order event ingested into ClickHouse. Amounts are
// stored in minor units (for example paise) to avoid floating-point errors.
type OrderEvent struct {
	EventTime   time.Time
	OrderID     uuid.UUID
	ProductID   string
	Category    string
	Quantity    uint32
	AmountMinor int64
}

// HourlyRevenue is one row of the pre-aggregated revenue rollup.
type HourlyRevenue struct {
	Hour         time.Time
	Category     string
	OrderCount   uint64
	RevenueMinor int64
}
