package itmagent

import (
	"context"
	"time"

	"github.com/example/itm-agent/proto/event"
)

// RecordQuery records a database query event.
func (a *agentImpl) RecordQuery(ctx context.Context, query string, durationNs int64, err error, metadata map[string]string) {
	traceID := getTraceID(ctx)
	spanID := getSpanID(ctx) // This is the parent span (HTTP request). 
    // Ideally we'd generate a new span ID for this query, but for flat event stream, parent span is fine or just recording it.
    
    // If we want to show it as a child in a trace view, we'd need a distinct span ID and ParentSpanID field.
    // The Event proto only has SpanId. Let's assume it represents the operation's span ID.
    // So we should generate a NEW span ID for the DB call.
    if traceID != "" {
        // If we are in a trace, this is a child span
         spanID = generateID()
    }

	tags := make(map[string]string)
	if metadata != nil {
		for k, v := range metadata {
			tags[k] = v
		}
	}
	// Truncate query if too long?
	if len(query) > 1000 {
		tags["query"] = query[:997] + "..."
	} else {
		tags["query"] = query
	}

	evt := &event.Event{
		TraceId:     traceID,
		SpanId:      spanID,
		ServiceName: a.cfg.ServiceName,
		EventType:   event.EventType_DB_QUERY,
		TimestampNs: time.Now().UnixNano() - durationNs,
		DurationNs:  durationNs,
		Name:        "DB Query", // Could parse table name from query
		Tags:        tags,
	}

	if err != nil {
		evt.Error = err.Error()
		evt.EventType = event.EventType_ERROR
	}

	a.RecordEvent(ctx, evt)
}
