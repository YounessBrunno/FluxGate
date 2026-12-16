package middleware


import (
	"net/http"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
)




func NewTokenBucketMiddleware(tokenBucket *shaping.TokenBucket, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        if !tokenBucket.Allow() {
            http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
            return
        }

		next.ServeHTTP(w, r)
	})
		
}
