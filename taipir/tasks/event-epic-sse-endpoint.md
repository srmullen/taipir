---
name: event-epic-sse-endpoint
description: Add a Server-Sent Events endpoint to the HTTP server for real-time task change streaming
lane: cancelled
tags: events, go, http, sse, frontend
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-emit-on-change
---

# Goals

- Add `GET /api/events` SSE endpoint to the HTTP server
- Push events to connected clients as they happen (no polling required)
- Handle client disconnects without goroutine leaks

# Implementation

Add `handleEvents` to `pkg/server/handlers.go`:

```go
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "streaming not supported", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    ch := make(chan events.Event, 16)
    s.bus.Subscribe(events.WildcardKind, func(e events.Event) {
        select {
        case ch <- e:
        default: // drop if buffer full; client is too slow
        }
    })

    for {
        select {
        case e := <-ch:
            data, _ := json.Marshal(e)
            fmt.Fprintf(w, "data: %s\n\n", data)
            flusher.Flush()
        case <-r.Context().Done():
            return
        }
    }
}
```

Define `WildcardKind Kind = "*"` in `pkg/events/events.go` so the SSE handler
can subscribe to all events without using a bare string literal.

Register the route in `pkg/server/server.go`:
```go
mux.HandleFunc("GET /api/events", s.handleEvents)
```

The existing CORS middleware already sets `Access-Control-Allow-Origin: *`, which
is sufficient for `EventSource` in the browser.

Add a test in `pkg/server/handlers_test.go`:
- Connect to `GET /api/events` via `httptest.NewServer`
- Trigger a task create via `POST /api/tasks`
- Assert that the SSE stream delivers a `task.created` event

# Acceptance Criteria

- `GET /api/events` responds with `Content-Type: text/event-stream`
- Creating or updating a task while a client is connected causes an SSE event to be pushed
- Closing the client connection (context cancellation) stops the handler goroutine cleanly
- `go test ./pkg/server/...` passes
- `go build ./...` succeeds
