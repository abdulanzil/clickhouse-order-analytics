# ClickHouse Order Analytics

A real-time order analytics service built with Go and ClickHouse.

The point of this project is the **materialized-view rollup** — ClickHouse's signature pattern for keeping analytics queries instant no matter how much raw data accumulates. Raw events land in one table; a materialized view pre-aggregates them into a small summary table as they arrive, and queries read the summary, not the raw events.

## Why ClickHouse here

This is an analytics (OLAP) workload: events are immutable and append-only, ingest is high-volume, and reads are aggregations over time ranges (revenue per hour, per category). There are no row updates and no point lookups. ClickHouse's columnar storage and pre-aggregation make these queries fast over billions of rows — and using it for transactional work or single-row reads would be the wrong tool.

## The data model

Raw events go into a `MergeTree` table, partitioned by month and sorted by the columns queries filter on:

```sql
CREATE TABLE order_events (
  event_time   DateTime,
  order_id     UUID,
  product_id   String,
  category     String,
  quantity     UInt32,
  amount_minor Int64
) ENGINE = MergeTree
PARTITION BY toYYYYMM(event_time)
ORDER BY (event_time, category);
```

A `SummingMergeTree` table holds the rollup, and a materialized view fills it on every insert:

```sql
CREATE TABLE revenue_by_hour (
  hour          DateTime,
  category      String,
  order_count   UInt64,
  revenue_minor Int64
) ENGINE = SummingMergeTree
PARTITION BY toYYYYMM(hour)
ORDER BY (hour, category);

CREATE MATERIALIZED VIEW revenue_by_hour_mv TO revenue_by_hour AS
SELECT toStartOfHour(event_time) AS hour, category,
       count() AS order_count, sum(amount_minor) AS revenue_minor
FROM order_events
GROUP BY hour, category;
```

As rows are inserted into `order_events`, the materialized view computes per-hour, per-category totals and writes them to `revenue_by_hour`. A revenue query then scans a tiny rollup instead of the full event history. The `ORDER BY` (ClickHouse's sorting key) and monthly `PARTITION BY` are the modelling decisions that make both ingest and reads efficient.

## Stack

- Go (standard-library HTTP server, method-based routing)
- ClickHouse 24.8
- clickhouse-go v2 (driver, with batch insert API)
- Docker Compose

## Project structure

```
cmd/
  api/         API entrypoint
  bootstrap/   one-shot schema application
internal/
  config/      environment configuration
  clickhouse/  connection
  analytics/   event type, repository, HTTP handlers
migrations/    ClickHouse schema
```

## Running it

Resolve the dependencies and lock file first:

```bash
go get github.com/ClickHouse/clickhouse-go/v2@latest
go mod tidy
```

Then start everything:

```bash
docker compose up --build
```

Compose waits for ClickHouse to be healthy, runs the one-shot bootstrap that applies the schema, then starts the API on port 8080.

## Trying it

Ingest a batch of events (note the request body is a JSON array — ClickHouse is built for batched inserts, not one row at a time):

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '[
    {"productId":"keyboard-minilab-3","category":"electronics","quantity":1,"amountMinor":942900},
    {"productId":"book-clean-code","category":"books","quantity":2,"amountMinor":90000},
    {"productId":"usb-c-cable","category":"electronics","quantity":3,"amountMinor":45000}
  ]'
```

Query revenue per hour for the last 24 hours (default range):

```bash
curl "http://localhost:8080/analytics/revenue"
```

Filter by category and time range:

```bash
curl "http://localhost:8080/analytics/revenue?category=electronics&from=2026-06-01T00:00:00Z&to=2026-07-01T00:00:00Z"
```

The result comes from the pre-aggregated rollup, not a scan of every event.

## Design notes

- **Pre-aggregation at insert time:** the materialized view does the grouping work once, on write, so reads stay cheap as raw data grows.
- **Query-time re-aggregation:** revenue queries still `sum()` and `GROUP BY` over the rollup, because `SummingMergeTree` merges partial rows in the background and a read may see them before a merge completes.
- **Batched ingest:** events are inserted in batches via the driver's batch API; many tiny inserts are an anti-pattern in ClickHouse.
- **Money as integers:** amounts are stored in minor units to avoid floating-point rounding.

## Known limitations and next steps

- **Kafka ingestion:** ClickHouse has a native Kafka table engine that can consume a topic directly into `order_events` via a materialized view. That would wire this service to a Kafka event stream with no application code in the ingest path.
- **More rollups:** top products, revenue by country, or daily summaries would each be another materialized view over the same raw events.
- **TTL and tiering:** raw events could be expired or moved to cheaper storage with a `TTL` clause once their rollups are computed.
- **Single node:** the compose setup runs one ClickHouse node for local use; production uses a cluster with replication and sharding.
