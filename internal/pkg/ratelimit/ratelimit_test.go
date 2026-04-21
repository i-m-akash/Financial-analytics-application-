package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	limits := []WindowLimit{
		{Window: time.Second, Limit: 2},
	}
	rl := NewRateLimiter("test", limits, nil)

	start := time.Now()

	// First 2 requests should be immediate
	for i := 0; i < 2; i++ {
		err := rl.Wait(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	elapsed := time.Since(start)
	if elapsed > 100*time.Millisecond {
		t.Errorf("expected immediate completion, took %v", elapsed)
	}

	// 3rd request should wait
	err := rl.Wait(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	elapsed = time.Since(start)
	if elapsed < time.Second {
		t.Errorf("expected at least 1s wait, took %v", elapsed)
	}
}

func TestRateLimiterMultipleWindows(t *testing.T) {
	limits := []WindowLimit{
		{Window: 100 * time.Millisecond, Limit: 2},
		{Window: 500 * time.Millisecond, Limit: 4},
	}
	rl := NewRateLimiter("test_multi", limits, nil)

	start := time.Now()
	for i := 0; i < 4; i++ {
		_ = rl.Wait(context.Background())
	}

	elapsed := time.Since(start)
	// Requests 1,2 immediate. Request 3 waits for 100ms window. Request 4 waits for 100ms window.
	// Actually request 3 waits until req 1 is out of 100ms window.
	if elapsed < 100*time.Millisecond {
		t.Errorf("expected some wait, took %v", elapsed)
	}

	// 5th request should hit 500ms limit
	_ = rl.Wait(context.Background())
	elapsed = time.Since(start)
	if elapsed < 500*time.Millisecond {
		t.Errorf("expected at least 500ms wait for 5th request, took %v", elapsed)
	}
}
