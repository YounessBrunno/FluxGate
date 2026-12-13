package middleware


import (
	"net/http"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
)




func NewTokenBucketMiddleware(maxTokens int, refillRate int, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        if err := shaping.NewTokenBucket(maxTokens, refillRate); err != nil {
			http.Error(w, "Request rejected due to rate limiting", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
		
}