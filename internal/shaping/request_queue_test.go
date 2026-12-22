package shaping

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRequestQueueAdmitsWaitersInOrder(t *testing.T) {
	semaphore, err := NewSemaphore(1)
	if err != nil {
		t.Fatal(err)
	}
	queue, err := NewRequestQueue(2, semaphore)
	if err != nil {
		t.Fatal(err)
	}

	if err := queue.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}

	secondAdmitted := make(chan struct{})
	go func() {
		if err := queue.Wait(context.Background()); err == nil {
			close(secondAdmitted)
		}
	}()

	select {
	case <-secondAdmitted:
		t.Fatal("second request was admitted before the first completed")
	case <-time.After(30 * time.Millisecond):
	}

	queue.Done()

	select {
	case <-secondAdmitted:
	case <-time.After(time.Second):
		t.Fatal("second request was not admitted after the first completed")
	}
}

func TestRequestQueueRejectsWhenWaitingLineIsFull(t *testing.T) {
	semaphore, _ := NewSemaphore(1)
	queue, _ := NewRequestQueue(1, semaphore)

	if err := queue.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}

	waiting := make(chan struct{})
	go func() {
		_ = queue.Wait(context.Background())
		close(waiting)
	}()

	
	time.Sleep(30 * time.Millisecond)
	if err := queue.Wait(context.Background()); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("got %v, want ErrQueueFull", err)
	}

	queue.Done()
	select {
	case <-waiting:
	case <-time.After(time.Second):
		t.Fatal("waiting request was not admitted")
	}
}
