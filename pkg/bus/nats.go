package bus

import (
	"context"
	"strings"

	"github.com/nats-io/nats.go"
)

// NATSBus implements EventBus using NATS + JetStream. It reconnects automatically
// and falls back gracefully when NATS is unavailable.
type NATSBus struct {
	nc *nats.Conn
	js nats.JetStreamContext
}

// NewNATSBus connects to the NATS server at url and returns a NATSBus.
// The connection retries indefinitely on disconnect (MaxReconnects(-1)).
func NewNATSBus(url string) (*NATSBus, error) {
	nc, err := nats.Connect(url,
		nats.MaxReconnects(-1),
		nats.Name("taipir"),
	)
	if err != nil {
		return nil, err
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, err
	}

	return &NATSBus{nc: nc, js: js}, nil
}

// EnsureStream creates or verifies the JetStream stream with the given subjects.
func (b *NATSBus) EnsureStream(name string, subjects []string) error {
	_, err := b.js.StreamInfo(name)
	if err == nil {
		return nil // stream already exists
	}
	_, err = b.js.AddStream(&nats.StreamConfig{
		Name:     name,
		Subjects: subjects,
	})
	return err
}

// Publish sends data to the given subject. Subjects captured by the JetStream
// stream are published via js.Publish; others via plain nc.Publish.
func (b *NATSBus) Publish(_ context.Context, subject string, data []byte) error {
	// Always use JetStream publish so messages are persisted.
	_, err := b.js.Publish(subject, data)
	if err != nil {
		// Fall back to core NATS for subjects not covered by the stream.
		return b.nc.Publish(subject, data)
	}
	return nil
}

// Subscribe registers a handler for messages matching subject (NATS wildcard syntax).
// Returns a cancel function that unsubscribes.
func (b *NATSBus) Subscribe(subject string, handler Handler) (cancel func(), err error) {
	durableName := subjectToDurable(subject)

	sub, err := b.js.Subscribe(subject,
		func(msg *nats.Msg) {
			_ = handler(context.Background(), msg.Subject, msg.Data)
			_ = msg.Ack()
		},
		nats.Durable(durableName),
		nats.DeliverNew(),
		nats.AckExplicit(),
	)
	if err != nil {
		// Fall back to core NATS subscribe for subjects not captured by JetStream.
		coreSub, coreErr := b.nc.Subscribe(subject, func(msg *nats.Msg) {
			_ = handler(context.Background(), msg.Subject, msg.Data)
		})
		if coreErr != nil {
			return nil, coreErr
		}
		return func() { _ = coreSub.Unsubscribe() }, nil
	}

	return func() { _ = sub.Unsubscribe() }, nil
}

// Close drains and closes the NATS connection.
func (b *NATSBus) Close() {
	b.nc.Drain() //nolint:errcheck
}

// subjectToDurable converts a NATS subject pattern to a safe durable consumer name.
// NATS durable names must not contain dots, spaces, or wildcard chars.
func subjectToDurable(subject string) string {
	r := strings.NewReplacer(".", "_", "*", "star", ">", "gt", " ", "_")
	return "taipir_" + r.Replace(subject)
}
