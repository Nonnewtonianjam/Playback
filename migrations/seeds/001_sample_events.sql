-- Seed Data for testing
-- Trace 1: Happy path Checkout
INSERT INTO events (
    trace_id, span_id, parent_span_id, service_name, event_type, timestamp, duration_ms, 
    http_method, http_path, http_status_code, attributes
) VALUES 
('t1', 's1', '', 'checkout-service', 'span', '2026-01-15 10:00:00.000', 500, 'POST', '/api/checkout', 200, {'customer_id': '123'}),
('t1', 's2', 's1', 'payment-service', 'span', '2026-01-15 10:00:00.100', 300, 'POST', '/process', 200, {'currency': 'USD'}),
('t1', 's3', 's2', 'payment-db', 'span', '2026-01-15 10:00:00.150', 50, '', '', 0, {'db.statement': 'INSERT INTO payments...'});

-- Trace 2: Error path Login
INSERT INTO events (
    trace_id, span_id, parent_span_id, service_name, event_type, timestamp, duration_ms, 
    http_method, http_path, http_status_code, error_message, attributes
) VALUES 
('t2', 's10', '', 'auth-service', 'span', '2026-01-15 10:05:00.000', 120, 'POST', '/api/login', 500, 'Invalid credentials', {'user': 'admin'}),
('t2', 's11', 's10', 'auth-service', 'error', '2026-01-15 10:05:00.100', 0, '', '', 0, 'Password mismatch exception', {});

-- Trace 3: Background Job
INSERT INTO events (
    trace_id, span_id, parent_span_id, service_name, event_type, timestamp, duration_ms, 
    attributes
) VALUES 
('t3', 's20', '', 'worker-service', 'span', '2026-01-15 10:10:00.000', 5000, {'job_id': 'job_999'});
