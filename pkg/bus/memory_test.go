package bus

import (
	"context"
	"testing"
)

func TestMemoryBus_Publish_MatchingSubscriber(t *testing.T) {
	b := NewMemoryBus()
	var got string

	_, _ = b.Subscribe("foo.bar", func(_ context.Context, subject string, data []byte) error {
		got = string(data)
		return nil
	})

	_ = b.Publish(context.Background(), "foo.bar", []byte("hello"))
	if got != "hello" {
		t.Errorf("expected handler called with %q, got %q", "hello", got)
	}
}

func TestMemoryBus_Publish_NoSubscriber(t *testing.T) {
	b := NewMemoryBus()
	// Should not error when there are no subscribers.
	if err := b.Publish(context.Background(), "foo.bar", []byte("x")); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestMemoryBus_Cancel(t *testing.T) {
	b := NewMemoryBus()
	called := 0

	cancel, _ := b.Subscribe("a.b", func(_ context.Context, _ string, _ []byte) error {
		called++
		return nil
	})

	_ = b.Publish(context.Background(), "a.b", []byte("x"))
	cancel()
	_ = b.Publish(context.Background(), "a.b", []byte("x"))

	if called != 1 {
		t.Errorf("expected handler called once after cancel, got %d", called)
	}
}

func TestMemoryBus_WildcardStar(t *testing.T) {
	b := NewMemoryBus()
	var subjects []string

	_, _ = b.Subscribe("foo.*.bar", func(_ context.Context, subject string, _ []byte) error {
		subjects = append(subjects, subject)
		return nil
	})

	_ = b.Publish(context.Background(), "foo.anything.bar", nil)
	_ = b.Publish(context.Background(), "foo.other.bar", nil)
	_ = b.Publish(context.Background(), "foo.bar", nil)            // should not match
	_ = b.Publish(context.Background(), "foo.a.b.bar", nil)        // should not match

	if len(subjects) != 2 {
		t.Errorf("expected 2 matches, got %d: %v", len(subjects), subjects)
	}
}

func TestMemoryBus_WildcardGT(t *testing.T) {
	b := NewMemoryBus()
	count := 0

	_, _ = b.Subscribe("taipir.tasks.>", func(_ context.Context, _ string, _ []byte) error {
		count++
		return nil
	})

	_ = b.Publish(context.Background(), "taipir.tasks.my-task.events", nil)
	_ = b.Publish(context.Background(), "taipir.tasks.other-task.state", nil)
	_ = b.Publish(context.Background(), "taipir.tasks.x.state.review", nil)
	_ = b.Publish(context.Background(), "other.subject", nil) // should not match

	if count != 3 {
		t.Errorf("expected 3 matches, got %d", count)
	}
}

func TestMatchSubject(t *testing.T) {
	tests := []struct {
		pattern string
		subject string
		want    bool
	}{
		{"foo.bar", "foo.bar", true},
		{"foo.bar", "foo.baz", false},
		{"foo.*", "foo.bar", true},
		{"foo.*", "foo.bar.baz", false},
		{"foo.>", "foo.bar", true},
		{"foo.>", "foo.bar.baz", true},
		{"foo.>", "foo", false},
		{"taipir.tasks.*.state", "taipir.tasks.my-task.state", true},
		{"taipir.tasks.*.state", "taipir.tasks.a.b.state", false},
		{"taipir.tasks.*.state.>", "taipir.tasks.my-task.state.review", true},
	}

	for _, tt := range tests {
		got := matchSubject(tt.pattern, tt.subject)
		if got != tt.want {
			t.Errorf("matchSubject(%q, %q) = %v, want %v", tt.pattern, tt.subject, got, tt.want)
		}
	}
}
