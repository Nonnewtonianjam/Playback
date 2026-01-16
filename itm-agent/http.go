package itmagent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/example/itm-agent/proto/event"
)

func (a *agentImpl) InstrumentHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = generateID()
		}
		spanID := generateID()

		// Inject into context
		ctx := context.WithValue(r.Context(), "itm_trace_id", traceID)
		ctx = context.WithValue(ctx, "itm_span_id", spanID)

		// Create wrapped writer
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call next handler
		next.ServeHTTP(rw, r.WithContext(ctx))

		duration := time.Since(start)

		// Build metadata
		tags := map[string]string{
			"method":     r.Method,
			"path":       r.URL.Path,
			"host":       r.Host,
			"user_agent": r.UserAgent(),
			"status":     fmt.Sprintf("%d", rw.statusCode),
		}

		evt := &event.Event{
			TraceId:     traceID,
			SpanId:      spanID,
			ServiceName: a.cfg.ServiceName,
			EventType:   event.EventType_HTTP_REQUEST,
			TimestampNs: start.UnixNano(),
			DurationNs:  duration.Nanoseconds(),
			Name:        fmt.Sprintf("%s %s", r.Method, r.URL.Path),
			Tags:        tags,
		}

		if rw.statusCode >= 500 {
			evt.EventType = event.EventType_ERROR
			evt.Error = fmt.Sprintf("HTTP %d", rw.statusCode)
		}

		a.RecordEvent(ctx, evt)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func generateID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano()) // Fallback
	}
	return hex.EncodeToString(b)
}
