package shaping

import (
	"context"
	"testing"
	"time"
)

func TestAcquireWaitsUntilRelease(t *testing.T) {
	sem, err := NewSemaphore(1)
	if err != nil {
		t.Fatal(err)
	}

	// Take the only permit.
	if err := sem.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}

	acquired := make(chan struct{})

	go func() {
		_ = sem.Acquire(context.Background()) // must wait here
		close(acquired)
	}()

	select {
	case <-acquired:
		t.Fatal("second Acquire should still be waiting")
	case <-time.After(50 * time.Millisecond):

	}
	sem.Release() // free the permit

	select {
	case <-acquired:
		// Good: waiting goroutine acquired the freed permit.
	case <-time.After(time.Second):
		t.Fatal("second Acquire did not continue after Release")
	}
}

func TestAcquireStopsWhenContextExpires(t *testing.T) {
	sem, _ := NewSemaphore(1)
	_ = sem.Acquire(context.Background()) 
	
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := sem.Acquire(ctx)

	if err != context.DeadlineExceeded {
		t.Fatalf("got %v, want DeadlineExceeded", err)
	}
}