# ClickHouse Telemetry Queries

Here are some common queries to run against the schema.

## 1. Trace Waterfall
Reconstruct a full trace with parent-child relationships.

```sql
SELECT 
    span_id,
    parent_span_id,
    service_name,
    timestamp,
    duration_ms,
    http_method,
    http_path,
    http_status_code,
    error_message
FROM events
WHERE trace_id = 't1'
ORDER BY timestamp;
```

## 2. Service Dependency Graph
Find which services call which other services (A -> B).

```sql
SELECT
    parent.service_name as caller,
    child.service_name as callee,
    count() as calls,
    avg(child.duration_ms) as avg_latency
FROM events AS child
JOIN events AS parent ON child.parent_span_id = parent.span_id
WHERE child.event_type = 'span' 
  AND parent.event_type = 'span'
  AND child.trace_id = parent.trace_id -- Optimization
GROUP BY caller, callee
ORDER BY calls DESC;
```

## 3. Top Error-Prone Endpoints
Find which HTTP endpoints are failing the most.

```sql
SELECT
    service_name,
    http_method,
    http_path,
    countIf(http_status_code >= 500 OR event_type = 'error') as errors,
    count() as total,
    round(errors / total * 100, 2) as error_rate_pct
FROM events
WHERE event_type = 'span' AND http_path IS NOT NULL
GROUP BY service_name, http_method, http_path
HAVING total > 10
ORDER BY error_rate_pct DESC;
```

## 4. Service Latency Heatmap (Quantiles)
Using the materialized view for fast dashboards.

```sql
SELECT
    service_name,
    timestamp,
    request_count,
    duration_quantiles
FROM service_metrics_1m
WHERE service_name = 'checkout-service'
  AND timestamp >= now() - INTERVAL 1 HOUR
ORDER BY timestamp;
```

## 5. Trace Search (Bloom Filter Test)
Search for a trace by ID (should be super fast).

```sql
SELECT * FROM events WHERE trace_id = 't1';
```

## 6. Full Text Search on Logs
Search for error messages.

```sql
SELECT timestamp, service_name, error_message 
FROM events 
WHERE event_type = 'error' 
  AND hasToken(error_message, 'password');
```
