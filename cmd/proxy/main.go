package main

import (
	"context"
	"github.com/YounessBrunno/FluxGate/internal/config"
	"github.com/YounessBrunno/FluxGate/internal/middleware"
	"github.com/YounessBrunno/FluxGate/internal/proxy"
	"github.com/YounessBrunno/FluxGate/internal/shaping"
	"log"
	"net/http"
	"net/url"
	"time"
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

	go tokenBucket.Refill(context.Background())

	// Create a semaphore for concurrency control
	semaphore, err := shaping.NewSemaphore(cfg.MaxConcurrentRequests)
	if err != nil {
		log.Fatal("Failed to create semaphore:", err)
	}

	requestQueue, err := shaping.NewRequestQueue(cfg.QueueCapacity, semaphore)
	if err != nil {
		log.Fatal("Failed to create request queue:", err)
	}

	// Create a new proxy instance
	p, err := proxy.NewProxy(target)
	if err != nil {
		log.Fatal("Failed to create proxy:", err)
	}
	log.Printf("Proxy listening on %s", ":"+cfg.ProxyPort)

	handler := middleware.RequestLogger(
		middleware.NewTokenBucketMiddleware(tokenBucket,
			middleware.QueueMiddleware(requestQueue,
				middleware.ConcurrencyMiddleware(semaphore, p))),
	)

	server := &http.Server{
		Addr:              ":" + cfg.ProxyPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}
