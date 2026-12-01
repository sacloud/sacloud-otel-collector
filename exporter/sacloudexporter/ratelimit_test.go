package sacloudexporter

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRateLimiter_LimitsLinesPerWindow(t *testing.T) {
	const window = 200 * time.Millisecond
	l := newRateLimiter(10, 100, window)
	ctx := context.Background()

	start := time.Now()
	release, err := l.acquire(ctx, 6)
	if err != nil {
		t.Fatalf("acquire() error = %v", err)
	}
	completed := time.Now()
	release()

	// 6 + 6 lines exceed the limit of 10: the second request has to wait
	// until one window after the first one completed.
	if _, err := l.acquire(ctx, 6); err != nil {
		t.Fatalf("acquire() error = %v", err)
	}
	if waited := time.Since(completed); waited < window {
		t.Errorf("second acquire returned %v after the first request completed, want at least %v", waited, window)
	}
	if elapsed := time.Since(start); elapsed > 10*window {
		t.Errorf("second acquire took %v", elapsed)
	}
}

func TestRateLimiter_HoldsWhileInFlight(t *testing.T) {
	l := newRateLimiter(10, 100, time.Millisecond)

	// The first request is never released: it is still in flight.
	if _, err := l.acquire(context.Background(), 10); err != nil {
		t.Fatalf("acquire() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := l.acquire(ctx, 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("acquire() error = %v, want %v", err, context.DeadlineExceeded)
	}
}

func TestRateLimiter_LimitsRequestsPerWindow(t *testing.T) {
	const window = 200 * time.Millisecond
	l := newRateLimiter(1000, 2, window)
	ctx := context.Background()

	for range 2 {
		release, err := l.acquire(ctx, 1)
		if err != nil {
			t.Fatalf("acquire() error = %v", err)
		}
		release()
	}
	completed := time.Now()

	if _, err := l.acquire(ctx, 1); err != nil {
		t.Fatalf("acquire() error = %v", err)
	}
	if waited := time.Since(completed); waited < window-10*time.Millisecond {
		t.Errorf("third acquire returned after %v, want about %v", waited, window)
	}
}

func TestRateLimiter_CanceledAcquireReleasesLines(t *testing.T) {
	l := newRateLimiter(10, 1, time.Millisecond)

	// Use up the only request slot.
	if _, err := l.acquire(context.Background(), 1); err != nil {
		t.Fatalf("acquire() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := l.acquire(ctx, 9); err == nil {
		t.Fatal("acquire() succeeded, want an error")
	}

	// The 9 lines of the canceled acquire must be available again.
	if !l.lines.TryAcquire(9) {
		t.Error("lines were not released by the canceled acquire")
	}
}
