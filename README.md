# Token Bucket Context

## `internal/shaping/token_bucket.go`

```go
package shaping

import "time"

type TokenBucket struct {
	bucket chan struct{}
	bucketCapacity int
	refillRate     int
}

func NewTokenBucket(bucketCapacity int, refillRate int) (*TokenBucket, error) {
	return &TokenBucket{
		bucket:          make(chan struct{}, bucketCapacity),
		bucketCapacity: bucketCapacity,
		refillRate:     refillRate,
	}, nil
}

func (tb *TokenBucket) Allow() bool {
	if tb.bucketCapacity > 0 {
		<- tb.bucket
		return true
	}
	return false
}

func (tb *TokenBucket) Reject() bool {
	return tb.bucketCapacity <= 0
}

func (tb *TokenBucket) Refill() {
	ticker := time.NewTicker(1 * time.Second)
	
	defer ticker.Stop()

	for range ticker.C {
		for i := 0; i < tb.refillRate; i++ {
			select {
			case tb.bucket <- struct{}{}:

			default:
				// Bucket is full, stop refilling
			}
		}
	}
}
```

## `internal/middleware/token_bucket.go`

```go
package middleware


import (
	"net/http"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
)




func NewTokenBucketMiddleware(tokenBucket *shaping.TokenBucket, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        tokenBucket.Allow();

		next.ServeHTTP(w, r)
	})
		
}
```

## `cmd/proxy/main.go`

```go
package main

import (
	"log"
	"net/http"
	"time"
	"net/url"
    "github.com/YounessBrunno/FluxGate/internal/config"
	"github.com/YounessBrunno/FluxGate/internal/proxy"
	"github.com/YounessBrunno/FluxGate/internal/middleware"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

    // Parse the target URL for the reverse proxy ;)
    target, err := url.Parse("http://" + cfg.Host + ":" + cfg.ServerPort)
	if err != nil {
		log.Fatal("Failed to parse target URL:", err)
	}

	// Create a new token bucket
	tokenBucket, err := shaping.NewTokenBucket(cfg.MaxTokens, cfg.RefillRate)
	if err != nil {
		log.Fatal("Failed to create token bucket:", err)
	}

	// Create a semaphore for concurrency control
	semaphore, err := shaping.NewSemaphore(cfg.MaxConcurrentRequests)
	if err != nil {
		log.Fatal("Failed to create semaphore:", err)
	}


    // Create a new proxy instance	
	p, err := proxy.NewProxy(target)
	if err != nil {
		log.Fatal("Failed to create proxy:", err)
	}
	log.Printf("Proxy listening on %s", ":" + cfg.ProxyPort)

	
	handler := middleware.RequestLogger(
		middleware.NewTokenBucketMiddleware(tokenBucket,
			middleware.ConcurrencyMiddleware(semaphore, p)),
    )

	server := &http.Server{
		Addr:    ":" + cfg.ProxyPort,
		Handler: handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
        WriteTimeout:      15 * time.Second,
        IdleTimeout:       60 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}
```
