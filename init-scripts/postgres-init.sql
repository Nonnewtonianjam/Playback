-- Create metadata tables
CREATE TABLE IF NOT EXISTS services (
    service_name VARCHAR(255) PRIMARY KEY,
    first_seen TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_seen TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    version VARCHAR(50),
    environment VARCHAR(50)
);

-- Add index
CREATE INDEX idx_services_last_seen ON services(last_seen);
