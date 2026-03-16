package bus

import (
	"context"
	"strings"
	"sync"
)

// MemoryBus is an in-process EventBus for testing and single-process deployments.
// It supports NATS-style wildcards: * matches a single dot-separated segment,
// > matches all remaining segments.
type MemoryBus struct {
	mu   sync.RWMutex
	subs []*subscription
}

type subscription struct {
	pattern string
	handler Handler
	active  bool
}

// NewMemoryBus returns an initialized MemoryBus.
func NewMemoryBus() *MemoryBus {
	return &MemoryBus{}
}

// Publish delivers data to all subscribers whose pattern matches subject.
// Handlers are called synchronously in the order they were registered.
func (b *MemoryBus) Publish(ctx context.Context, subject string, data []byte) error {
	b.mu.RLock()
	subs := make([]*subscription, len(b.subs))
	copy(subs, b.subs)
	b.mu.RUnlock()

	for _, s := range subs {
		if s.active && matchSubject(s.pattern, subject) {
			// Best-effort: ignore handler errors to avoid blocking other subscribers.
			_ = s.handler(ctx, subject, data)
		}
	}
	return nil
}

// Subscribe registers a handler for messages matching pattern.
// Returns a cancel function that removes the subscription.
func (b *MemoryBus) Subscribe(subject string, handler Handler) (cancel func(), err error) {
	s := &subscription{
		pattern: subject,
		handler: handler,
		active:  true,
	}

	b.mu.Lock()
	b.subs = append(b.subs, s)
	b.mu.Unlock()

	cancel = func() {
		b.mu.Lock()
		s.active = false
		b.mu.Unlock()
	}
	return cancel, nil
}

// matchSubject reports whether pattern matches subject using NATS wildcard conventions:
//   - * matches exactly one dot-separated token
//   - > matches one or more remaining tokens (must be the last token in pattern)
func matchSubject(pattern, subject string) bool {
	pp := strings.Split(pattern, ".")
	sp := strings.Split(subject, ".")

	for i, tok := range pp {
		if tok == ">" {
			// > matches everything from here on (at least one token must remain).
			return i < len(sp)
		}
		if i >= len(sp) {
			return false
		}
		if tok != "*" && tok != sp[i] {
			return false
		}
	}
	return len(pp) == len(sp)
}
