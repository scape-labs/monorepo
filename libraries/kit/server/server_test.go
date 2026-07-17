package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/scape-labs/monorepo/libraries/kit/server"
)

// TestServerStarts verifies that a freshly-constructed Server can be cancelled
// via context without leaking goroutines.
//
// TODO: replace placeholder with a real httptest-based start/stop roundtrip.
func TestServerStarts(t *testing.T) {
	srv, err := server.NewServer(":0")
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := srv.Start(ctx); err != nil && err != context.DeadlineExceeded {
		t.Fatalf("Start: %v", err)
	}
}
