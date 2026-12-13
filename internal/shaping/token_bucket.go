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
