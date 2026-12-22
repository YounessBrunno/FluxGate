package shaping

import (
	"context"
	"errors"
)

var ErrInvalidLimit = errors.New("semaphore limit must be positive")

type Semaphore struct {
	permits chan struct{}
}

func NewSemaphore(limit int) (*Semaphore, error) {
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}

	return &Semaphore{
		permits: make(chan struct{}, limit),
	}, nil
}

func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.permits <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()

	}
}

func (s *Semaphore) Release() {

	<-s.permits
}


func (s *Semaphore) Limit() int {
	return cap(s.permits)
}
