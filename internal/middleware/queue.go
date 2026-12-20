package middleware


import (
	"context"
	"net/http"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
	
)

func QueueMiddleware(queue *shaping.RequestQueue, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ctx := context.Background()

        queue.Enqueue(r, ctx)



		req := queue.Dequeue(ctx)


		next.ServeHTTP(w, req)
	})
		
	
}