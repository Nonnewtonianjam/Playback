package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/example/itm-agent"
)

func main() {
	// 1. Configure
	cfg := itmagent.DefaultConfig()
	cfg.ServiceName = "example-service"
	cfg.IngestEndpoint = "localhost:9090" // Default ingest port

	// 2. Initialize
	agent, err := itmagent.New(cfg)
	if err != nil {
		log.Fatalf("Failed to init agent: %v", err)
	}

	ctx := context.Background()
	// 3. Start
	if err := agent.Start(ctx); err != nil {
		log.Printf("Warning: agent failed to start: %v", err)
	}
	defer agent.Stop(ctx)

	// Define handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate DB Work
		dbStart := time.Now()
		time.Sleep(20 * time.Millisecond)
		
		// Record DB Query manually
		agent.RecordQuery(r.Context(), "SELECT * FROM users WHERE active = 1", 
			time.Since(dbStart).Nanoseconds(), nil, map[string]string{"table": "users"})

		// Simulate Error
		if r.URL.Query().Get("error") == "true" {
			err := errors.New("something went wrong")
			agent.RecordError(r.Context(), err) // Explicitly record error
			http.Error(w, "Internal Error", 500)
			return
		}

		w.Write([]byte("Hello from ITM Agent instrumented server!"))
	})

	// 4. Instrument Handler
	http.Handle("/", agent.InstrumentHTTP(handler))

	log.Println("Starting server on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
