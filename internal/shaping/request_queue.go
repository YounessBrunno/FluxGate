package shaping

import (
	"context"
	"net/http"
)


type RequestQueue struct {
	queue chan *http.Request
	capacity int
}


func NewRequestQueue(capacity int) *RequestQueue {
	return &RequestQueue{
		queue: make(chan *http.Request, capacity),
		capacity: capacity,
	}
}


func (rq *RequestQueue) Enqueue(req *http.Request, ctx context.Context) {
	rq.queue <- req
}

func (rq *RequestQueue) Dequeue(ctx context.Context) *http.Request {
	return <-rq.queue
}