CREATE DATABASE IF NOT EXISTS analytics;

CREATE TABLE IF NOT EXISTS analytics.order_events (
  event_time   DateTime,
  order_id     UUID,
  product_id   String,
  category     String,
  quantity     UInt32,
  amount_minor Int64
) ENGINE = MergeTree
PARTITION BY toYYYYMM(event_time)
ORDER BY (event_time, category);

CREATE TABLE IF NOT EXISTS analytics.revenue_by_hour (
  hour          DateTime,
  category      String,
  order_count   UInt64,
  revenue_minor Int64
) ENGINE = SummingMergeTree
PARTITION BY toYYYYMM(hour)
ORDER BY (hour, category);

CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.revenue_by_hour_mv
TO analytics.revenue_by_hour AS
SELECT
  toStartOfHour(event_time) AS hour,
  category,
  count() AS order_count,
  sum(amount_minor) AS revenue_minor
FROM analytics.order_events
GROUP BY hour, category;
