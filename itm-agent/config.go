package itmagent

import "time"

// Config holds the configuration for the ITM Agent.
type Config struct {
	ServiceName    string
	IngestEndpoint string
	SamplingRate   float64
	SlowThreshold  time.Duration
	BatchSize      int
	FlushInterval  time.Duration
}

// DefaultConfig returns a configuration with sensible defaults.
func DefaultConfig() Config {
	return Config{
		ServiceName:    "unknown-service",
		IngestEndpoint: "localhost:9090", // Matching code-standards env var INGEST_PORT? No, standards say gRPC might be different
		SamplingRate:   1.0,              // 100% sampling by default
		SlowThreshold:  500 * time.Millisecond,
		BatchSize:      100,
		FlushInterval:  1 * time.Second,
	}
}
