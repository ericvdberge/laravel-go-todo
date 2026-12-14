package services

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Memo shares the result of a slow call between requests. Do runs fn once
// for a key; a request for the same key while it runs waits for it, and one
// shortly after gets its result. A failed call isn't kept. A call runs in
// the context of the request that started it: when that request goes away,
// the call is cancelled, and a request still waiting for it runs it anew.
type Memo[T any] struct {
	ttl     time.Duration
	mu      sync.Mutex
	entries map[string]*memoEntry[T]
}

type memoEntry[T any] struct {
	done    chan struct{}
	value   T
	err     error
	expires time.Time
}

func NewMemo[T any](ttl time.Duration) *Memo[T] {
	return &Memo[T]{ttl: ttl, entries: map[string]*memoEntry[T]{}}
}

func (m *Memo[T]) Do(ctx context.Context, key string, fn func(context.Context) (T, error)) (T, error) {
	for {
		entry, started := m.entry(key)
		if started {
			entry.value, entry.err = fn(ctx)
			m.mu.Lock()
			if entry.err != nil {
				delete(m.entries, key)
			} else {
				entry.expires = time.Now().Add(m.ttl)
			}
			m.mu.Unlock()
			close(entry.done)

			return entry.value, entry.err
		}

		select {
		case <-entry.done:
		case <-ctx.Done():
			var zero T

			return zero, ctx.Err()
		}
		// The request that started the call went away: run it for this one.
		if errors.Is(entry.err, context.Canceled) && ctx.Err() == nil {
			continue
		}

		return entry.value, entry.err
	}
}

// Forget drops the result kept for key, so the next Do runs fn again.
func (m *Memo[T]) Forget(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if e, ok := m.entries[key]; ok && !e.expires.IsZero() {
		delete(m.entries, key)
	}
}

// entry returns the entry for key, and whether the caller should run it.
func (m *Memo[T]) entry(key string) (*memoEntry[T], bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for k, e := range m.entries {
		if !e.expires.IsZero() && now.After(e.expires) {
			delete(m.entries, k)
		}
	}

	if e, ok := m.entries[key]; ok {
		return e, false
	}
	e := &memoEntry[T]{done: make(chan struct{})}
	m.entries[key] = e

	return e, true
}
