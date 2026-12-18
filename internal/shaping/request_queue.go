package shaping

import "net/http"


type RequestQueue struct {
	queue []*http.Request
}


func NewRequestQueue() *RequestQueue {
	return &RequestQueue{
		queue: make([]*http.Request, 5),
	}
}

