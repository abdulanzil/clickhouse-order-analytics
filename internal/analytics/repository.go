package analytics

import (
	"context"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Repository ingests events and reads aggregates from ClickHouse.
type Repository struct {
	conn driver.Conn
}

// NewRepository creates a Repository backed by the given ClickHouse connection.
func NewRepository(conn driver.Conn) *Repository {
	return &Repository{conn: conn}
}

// IngestEvents writes a batch of events in a single insert, the access pattern
// ClickHouse is optimised for.
func (r *Repository) IngestEvents(ctx context.Context, events []OrderEvent) error {
	batch, err := r.conn.PrepareBatch(ctx, "INSERT INTO order_events (event_time, order_id, product_id, category, quantity, amount_minor)")
	if err != nil {
		return err
	}
	for _, event := range events {
		if err := batch.Append(event.EventTime, event.OrderID, event.ProductID, event.Category, event.Quantity, event.AmountMinor); err != nil {
			return err
		}
	}
	return batch.Send()
}

// RevenueByHour reads the pre-aggregated rollup for a time range, optionally
// filtered by category. It re-aggregates at query time because SummingMergeTree
// merges partial rows in the background.
func (r *Repository) RevenueByHour(ctx context.Context, from, to time.Time, category string) ([]HourlyRevenue, error) {
	query := `SELECT hour, category, sum(order_count) AS order_count, sum(revenue_minor) AS revenue_minor
		FROM revenue_by_hour
		WHERE hour >= ? AND hour < ?`
	args := []any{from, to}
	if category != "" {
		query += " AND category = ?"
		args = append(args, category)
	}
	query += " GROUP BY hour, category ORDER BY hour, category"

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rollup []HourlyRevenue
	for rows.Next() {
		var row HourlyRevenue
		if err := rows.Scan(&row.Hour, &row.Category, &row.OrderCount, &row.RevenueMinor); err != nil {
			return nil, err
		}
		rollup = append(rollup, row)
	}
	return rollup, rows.Err()
}
