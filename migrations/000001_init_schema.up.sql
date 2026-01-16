-- Events Table: The core log/span storage
CREATE TABLE IF NOT EXISTS events (
    -- Primary Identifiers
    trace_id String CODEC(ZSTD(1)),
    span_id String CODEC(ZSTD(1)),
    parent_span_id String DEFAULT '' CODEC(ZSTD(1)),
    service_name LowCardinality(String) CODEC(ZSTD(1)),
    event_type Enum8('span' = 1, 'log' = 2, 'error' = 3),
    timestamp DateTime64(3) CODEC(Delta, ZSTD(1)),
    duration_ms UInt32 CODEC(ZSTD(1)),
    
    -- HTTP Context
    http_method LowCardinality(Nullable(String)) CODEC(ZSTD(1)),
    http_path Nullable(String) CODEC(ZSTD(1)),
    http_route Nullable(String) CODEC(ZSTD(1)), 
    http_status_code Nullable(UInt16) CODEC(ZSTD(1)),
    
    -- DB Context
    db_system Nullable(String) CODEC(ZSTD(1)),
    db_name Nullable(String) CODEC(ZSTD(1)),
    db_query Nullable(String) CODEC(ZSTD(1)),
    
    -- Error Context
    error_message Nullable(String) CODEC(ZSTD(1)),
    error_stack Nullable(String) CODEC(ZSTD(1)),
    
    -- Custom Attributes
    attributes Map(String, String) CODEC(ZSTD(1)),
    
    -- Resource Attributes (e.g. k8s pod, host) - stored in map for now or could be separate columns
    resource_attributes Map(String, String) CODEC(ZSTD(1)),

    -- Indexes for fast lookup
    INDEX idx_trace_id trace_id TYPE bloom_filter(0.01) GRANULARITY 1,
    INDEX idx_service service_name TYPE set(100) GRANULARITY 1,
    INDEX idx_http_path http_path TYPE bloom_filter(0.01) GRANULARITY 1,
    INDEX idx_error error_message TYPE tokenbf_v1(1024, 2, 0) GRANULARITY 1
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (service_name, timestamp, trace_id)
TTL timestamp + INTERVAL 30 DAY;

-- Service Registry: Derived from events to list all services
CREATE TABLE IF NOT EXISTS service_registry (
    service_name String,
    first_seen DateTime,
    last_seen DateTime,
    total_events SimpleAggregateFunction(sum, UInt64)
) ENGINE = AggregatingMergeTree()
ORDER BY service_name;

CREATE MATERIALIZED VIEW IF NOT EXISTS service_registry_mv TO service_registry AS
SELECT
    service_name,
    min(timestamp) as first_seen,
    max(timestamp) as last_seen,
    count() as total_events
FROM events
GROUP BY service_name;

-- Trace Summaries: Fast trace lookup by service and time
CREATE TABLE IF NOT EXISTS trace_summaries (
    trace_id String,
    service_name LowCardinality(String),
    start_time DateTime64(3),
    end_time DateTime64(3),
    span_count UInt32,
    error_count UInt32
) ENGINE = SummingMergeTree()
ORDER BY (service_name, start_time, trace_id)
TTL start_time + INTERVAL 30 DAY;

CREATE MATERIALIZED VIEW IF NOT EXISTS trace_summaries_mv TO trace_summaries AS
SELECT
    trace_id,
    service_name,
    min(timestamp) as start_time,
    max(timestamp) as end_time,
    count() as span_count,
    countIf(event_type = 'error') as error_count
FROM events
WHERE event_type = 'span'
GROUP BY trace_id, service_name;
