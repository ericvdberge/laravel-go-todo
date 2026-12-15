package services

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestMemoSharesACallUnderWayAndItsResult(t *testing.T) {
	memo := NewMemo[int](time.Minute)
	var runs atomic.Int32
	release := make(chan struct{})
	slow := func(context.Context) (int, error) { runs.Add(1); <-release; return 42, nil }

	got := make(chan int)
	go func() { v, _ := memo.Do(t.Context(), "k", slow); got <- v }()
	for runs.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	go func() { v, _ := memo.Do(t.Context(), "k", slow); got <- v }() // joins
	time.Sleep(10 * time.Millisecond)
	close(release)

	if a, b := <-got, <-got; a != 42 || b != 42 {
		t.Errorf("got %d and %d", a, b)
	}
	if v, _ := memo.Do(t.Context(), "k", slow); v != 42 || runs.Load() != 1 {
		t.Errorf("a later call got %d after %d runs, want the kept 42 after 1", v, runs.Load())
	}

	memo.Forget("k")
	memo.Do(t.Context(), "k", slow)
	if runs.Load() != 2 {
		t.Errorf("after Forget, %d runs, want 2", runs.Load())
	}
}

func TestMemoKeepsNoFailures(t *testing.T) {
	memo := NewMemo[int](time.Minute)
	var runs atomic.Int32
	fail := func(context.Context) (int, error) { runs.Add(1); return 0, errors.New("down") }

	memo.Do(t.Context(), "k", fail)
	memo.Do(t.Context(), "k", fail)
	if runs.Load() != 2 {
		t.Errorf("%d runs, want 2", runs.Load())
	}
}

func TestMemoRunsACallAgainWhenItsRequestWentAway(t *testing.T) {
	memo := NewMemo[int](time.Minute)
	first, cancel := context.WithCancel(t.Context())
	started := make(chan struct{})
	go memo.Do(first, "k", func(ctx context.Context) (int, error) { close(started); <-ctx.Done(); return 0, ctx.Err() })
	<-started

	got := make(chan int)
	go func() {
		v, _ := memo.Do(t.Context(), "k", func(context.Context) (int, error) { return 7, nil })
		got <- v
	}()
	time.Sleep(10 * time.Millisecond)
	cancel()

	if v := <-got; v != 7 {
		t.Errorf("got %d, want 7 from running the call again", v)
	}
}

func TestMemoForgetsResultsAfterTheirTime(t *testing.T) {
	memo := NewMemo[int](10 * time.Millisecond)
	var runs atomic.Int32
	fn := func(context.Context) (int, error) { runs.Add(1); return 1, nil }

	memo.Do(t.Context(), "k", fn)
	time.Sleep(20 * time.Millisecond)
	memo.Do(t.Context(), "k", fn)
	if runs.Load() != 2 {
		t.Errorf("%d runs, want 2", runs.Load())
	}
}
