//go:build integration

package bus

import (
	"context"
	"os"
	"testing"
	"time"
)

// Run with: go test -tags integration ./pkg/bus/...
// Requires a running NATS server (NATS_URL env var, defaults to nats://localhost:4222).

func TestNATSBus_PublishSubscribe(t *testing.T) {
	url := os.Getenv("NATS_URL")
	if url == "" {
		url = "nats://localhost:4222"
	}

	b, err := NewNATSBus(url)
	if err != nil {
		t.Fatalf("NewNATSBus: %v", err)
	}
	defer b.Close()

	subject := "test.bus.pubsub"
	received := make(chan string, 1)

	cancel, err := b.Subscribe(subject, func(_ context.Context, subj string, data []byte) error {
		received <- string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer cancel()

	if err := b.Publish(context.Background(), subject, []byte("hello-nats")); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	select {
	case msg := <-received:
		if msg != "hello-nats" {
			t.Errorf("got %q, want %q", msg, "hello-nats")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for NATS message")
	}
}
