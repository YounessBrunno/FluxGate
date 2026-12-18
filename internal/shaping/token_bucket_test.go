package shaping

import (
	"context"
	"testing"
	"time"
)

func TestNewTokenBucketRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name           string
		bucketCapacity int
		refillRate     int
	}{
		{name: "zero capacity", bucketCapacity: 0, refillRate: 1},
		{name: "negative capacity", bucketCapacity: -1, refillRate: 1},
		{name: "zero refill rate", bucketCapacity: 1, refillRate: 0},
		{name: "negative refill rate", bucketCapacity: 1, refillRate: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bucket, err := NewTokenBucket(tt.bucketCapacity, tt.refillRate)
			if err == nil {
				t.Fatal("expected invalid token bucket configuration to return an error")
			}
			if bucket != nil {
				t.Fatal("expected no token bucket when configuration is invalid")
			}
		})
	}
}

func TestTokenBucketStartsFull(t *testing.T) {
	tb, err := NewTokenBucket(5, 2)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		if !tb.Allow() {
			t.Fatalf("expected token %d to be available", i+1)
		}
	}

	if tb.Allow() {
		t.Fatal("expected bucket to be empty")
	}
}

func TestTokenBucketRejectsWhenEmpty(t *testing.T) {
	tb, err := NewTokenBucket(1, 1)
	if err != nil {
		t.Fatal(err)
	}

	tb.Allow()

	if tb.Allow() {
		t.Fatal("expected request to be rejected")
	}
}

func TestTokenBucketRefills(t *testing.T) {
	tb, err := NewTokenBucket(3, 2)
	if err != nil {
		t.Fatal(err)
	}

	// Empty the bucket
	for i := 0; i < 3; i++ {
		tb.Allow()
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go tb.Refill(ctx)

	// Wait for the first refill tick
	time.Sleep(1100 * time.Millisecond)

	// Refill rate is 2 tokens per second
	for i := 0; i < 2; i++ {
		if !tb.Allow() {
			t.Fatalf("expected token %d after refill", i+1)
		}
	}

	if tb.Allow() {
		t.Fatal("expected exactly 2 tokens after refill")
	}
}

func TestTokenBucketRefillDoesNotExceedCapacity(t *testing.T) {
	tb, err := NewTokenBucket(3, 5)
	if err != nil {
		t.Fatal(err)
	}

	// Make room for one token, then let a refill tick run. A refill rate larger
	// than the remaining capacity must not overfill the bucket.
	if !tb.Allow() {
		t.Fatal("expected initial token to be available")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go tb.Refill(ctx)
	time.Sleep(1100 * time.Millisecond)

	for i := 0; i < 3; i++ {
		if !tb.Allow() {
			t.Fatalf("expected token %d to be available after refill", i+1)
		}
	}
	if tb.Allow() {
		t.Fatal("expected refill to stop at bucket capacity")
	}
}

func TestTokenBucketRefillReturnsForCancelledContext(t *testing.T) {
	tb, err := NewTokenBucket(1, 1)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		tb.Refill(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Refill did not return after its context was cancelled")
	}
}
