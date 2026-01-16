package itmagent

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/example/itm-agent/proto/event"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"math/rand"
)

type Agent interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	RecordError(ctx context.Context, err error)
	RecordEvent(ctx context.Context, e *event.Event)
	InstrumentHTTP(handler http.Handler) http.Handler
	RecordQuery(ctx context.Context, query string, durationNs int64, err error, metadata map[string]string)
}

type agentImpl struct {
	cfg        Config
	eventQueue chan *event.Event
	conn       *grpc.ClientConn
	client     event.CollectorClient
	wg         sync.WaitGroup
	done       chan struct{}
	rng        *rand.Rand
    mu         sync.Mutex // for rng if needed, though usually strict correlation not needed for simplistic sampling
}

func New(cfg Config) (Agent, error) {
	return &agentImpl{
		cfg:        cfg,
		eventQueue: make(chan *event.Event, cfg.BatchSize*2),
		done:       make(chan struct{}),
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}, nil
}

func (a *agentImpl) Start(ctx context.Context) error {
	// Connect to gRPC ingest
	conn, err := grpc.DialContext(ctx, a.cfg.IngestEndpoint, 
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(), // Wait for connection? Might delay startup. Maybe remote WithBlock for non-blocking.
	)
    // Remove WithBlock to allow quick start up even if server down?
    // But then client creation might fail?
    // Standard practice: Connect in background. But we need client.
    
    // Let's retry:
    conn, err = grpc.Dial(a.cfg.IngestEndpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect to ingest service: %w", err)
	}
	a.conn = conn
	a.client = event.NewCollectorClient(conn)

	a.wg.Add(1)
	go a.worker()

	return nil
}

func (a *agentImpl) Stop(ctx context.Context) error {
	close(a.done)
	a.wg.Wait()
	
    // Close channel after worker is done? worker closes when done closes?
    // Actually worker needs to drain channel.
    
	if a.conn != nil {
		return a.conn.Close()
	}
	return nil
}

func (a *agentImpl) worker() {
	defer a.wg.Done()

	ticker := time.NewTicker(a.cfg.FlushInterval)
	defer ticker.Stop()

	var batch []*event.Event

	flush := func() {
		if len(batch) == 0 {
			return
		}
		// Send batch
		req := &event.EventBatch{Events: batch}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		_, err := a.client.SendEvents(ctx, req)
		if err != nil {
			// In production, log error or retry. For SDK, maybe print to stderr?
			// fmt.Printf("itm-agent: failed to send batch: %v\n", err)
		}
		// Reset batch
		batch = nil // or batch[:0] but carefully reuse
        // Allocating new slice is safer to avoid race conditions if we were returning it, 
        // but here we just sent it.
	}

	for {
		select {
		case e := <-a.eventQueue:
			batch = append(batch, e)
			if len(batch) >= a.cfg.BatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-a.done:
			flush()
            // Process remaining items in queue?
            // Simple approach: flush what we have and exit. 
            // Better: loop until queue empty.
			for len(a.eventQueue) > 0 {
                e := <-a.eventQueue
                batch = append(batch, e)
                if len(batch) >= a.cfg.BatchSize {
                    flush()
                }
            }
            flush()
			return
		}
	}
}

func (a *agentImpl) RecordEvent(ctx context.Context, e *event.Event) {
    // Sampling Logic
    if e.EventType != event.EventType_ERROR {
        // Simple random sampling
        // We ignored concurrency for rng, which is non-thread-safe. 
        // Should use crypto/rand or lock.
        // Or just float compare?
        if a.cfg.SamplingRate < 1.0 {
            if rand.Float64() > a.cfg.SamplingRate {
                return
            }
        }
    }

	select {
	case a.eventQueue <- e:
	default:
		// Drop event if queue full
		// Increase dropped metrics?
	}
}

func (a *agentImpl) RecordError(ctx context.Context, err error) {
    if err == nil {
        return
    }
    // Extract trace info from context if available
    // For now, placeholders
    e := &event.Event{
        TraceId: getTraceID(ctx),
        SpanId: getSpanID(ctx),
        ServiceName: a.cfg.ServiceName,
        EventType: event.EventType_ERROR,
        TimestampNs: time.Now().UnixNano(),
        Error: err.Error(),
    }
    a.RecordEvent(ctx, e)
}

// Helpers for context
// These should correspond to what InstrumentHTTP sets
func getTraceID(ctx context.Context) string {
    if v, ok := ctx.Value("itm_trace_id").(string); ok {
        return v
    }
    return ""
}

func getSpanID(ctx context.Context) string {
    if v, ok := ctx.Value("itm_span_id").(string); ok {
        return v
    }
    return ""
}
