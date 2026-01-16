-- Service Metrics per Minute
CREATE TABLE IF NOT EXISTS service_metrics_1m (
    service_name LowCardinality(String),
    timestamp DateTime,
    request_count SimpleAggregateFunction(sum, UInt64),
    error_count SimpleAggregateFunction(sum, UInt64),
    duration_sum SimpleAggregateFunction(sum, UInt64),
    duration_max SimpleAggregateFunction(max, UInt64),
    duration_quantiles AggregateFunction(quantiles(0.5, 0.9, 0.95, 0.99), UInt32)
) ENGINE = AggregatingMergeTree()
ORDER BY (service_name, timestamp)
TTL timestamp + INTERVAL 30 DAY;

CREATE MATERIALIZED VIEW IF NOT EXISTS service_metrics_1m_mv TO service_metrics_1m AS
SELECT
    service_name,
    toStartOfMinute(timestamp) as timestamp,
    count() as request_count,
    -- Count errors if event_type is error OR status code >= 500
    countIf(event_type = 'error' OR (http_status_code IS NOT NULL AND http_status_code >= 500)) as error_count,
    sum(duration_ms) as duration_sum,
    max(duration_ms) as duration_max,
    quantilesState(0.5, 0.9, 0.95, 0.99)(duration_ms) as duration_quantiles
FROM events
WHERE event_type = 'span'
GROUP BY service_name, toStartOfMinute(timestamp);
