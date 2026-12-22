package shaping

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrInvalidQueueCapacity = errors.New("queue capacity must be positive")
	ErrQueueFull            = errors.New("request queue is full")
	ErrNilSemaphore         = errors.New("request queue requires a semaphore")
)


type RequestQueue struct {
	capacity int
	limit    int
	mu      sync.Mutex
	waiters []*waiter
	active  int
}

type waiter struct {
	ready    chan struct{}
	admitted bool
}


func NewRequestQueue(capacity int, semaphore *Semaphore) (*RequestQueue, error) {
	if capacity <= 0 {
		return nil, ErrInvalidQueueCapacity
	}
	if semaphore == nil {
		return nil, ErrNilSemaphore
	}

	return &RequestQueue{
		capacity: capacity,
		limit:    semaphore.Limit(),
	}, nil
}


func (q *RequestQueue) Wait(ctx context.Context) error {
	w := &waiter{ready: make(chan struct{})}

	q.mu.Lock()
	if len(q.waiters) >= q.capacity {
		q.mu.Unlock()
		return ErrQueueFull
	}
	q.waiters = append(q.waiters, w)
	q.dispatchLocked()
	q.mu.Unlock()

	select {
	case <-w.ready:
		return nil
	case <-ctx.Done():
		q.cancel(w)
		return ctx.Err()
	}
}


func (q *RequestQueue) Done() {
	q.mu.Lock()
	q.active--
	q.dispatchLocked()
	q.mu.Unlock()
}

func (q *RequestQueue) cancel(w *waiter) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if w.admitted {
		q.active--
		q.dispatchLocked()
		return
	}

	for i, queued := range q.waiters {
		if queued == w {
			q.waiters = append(q.waiters[:i], q.waiters[i+1:]...)
			return
		}
	}
}


func (q *RequestQueue) dispatchLocked() {
	for q.active < q.limit && len(q.waiters) > 0 {
		w := q.waiters[0]
		q.waiters[0] = nil
		q.waiters = q.waiters[1:]

		w.admitted = true
		q.active++
		close(w.ready)
	}
}
