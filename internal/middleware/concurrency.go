package middleware

import (
	"net/http"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
)



func ConcurrencyMiddleware(semaphore *shaping.Semaphore, next http.Handler) http.Handler {
   return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
     
     if err := semaphore.Acquire(r.Context()); err != nil {
	   http.Error(w, "Too many concurrent requests", http.StatusTooManyRequests)
	   return
	 }
	 

	 defer semaphore.Release()

     next.ServeHTTP(w,r)
   })	

}