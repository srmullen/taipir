package bus

import "context"

// Handler is called when a message arrives on a subscribed subject.
// subject is the exact subject the message arrived on.
type Handler func(ctx context.Context, subject string, data []byte) error

// EventBus is the messaging abstraction used by the statechart engine and HTTP
// server. Implementations must be safe for concurrent use.
type EventBus interface {
	// Publish sends data to the given subject.
	Publish(ctx context.Context, subject string, data []byte) error

	// Subscribe registers a handler for messages matching subject.
	// subject may include wildcards: * matches a single segment, > matches all remaining.
	// Returns a function that cancels the subscription.
	Subscribe(subject string, handler Handler) (cancel func(), err error)
}
