package middleware

import (
	"errors"
	"net/http"

	"github.com/YounessBrunno/FluxGate/internal/shaping"
)


func QueueMiddleware(queue *shaping.RequestQueue, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,  r*http.Request) {
		if err := queue.Wait(r.Context()); err != nil {
			if errors.Is(err, shaping.ErrQueueFull) {
				http.Error(w, "Request queue is full", http.StatusServiceUnavailable)
				return
			}

			http.Error(w, "Request cancelled while waiting in queue", http.StatusServiceUnavailable)
			return
		}
		defer queue.Done()

		next.ServeHTTP(w, r)
	})
}
