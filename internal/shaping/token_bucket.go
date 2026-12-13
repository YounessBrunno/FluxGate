package shaping

import "time"

type TokenBucket struct {
	bucket chan int
	bucketCapacity int
	refillRate     int
}


func NewTokenBucket(bucketCapacity int, refillRate int) (*TokenBucket, error) {
	return &TokenBucket{
		bucket:          make(chan int, bucketCapacity),
		bucketCapacity: bucketCapacity,
		refillRate:     refillRate,
	}, nil
}

func (tb *TokenBucket) Allow() bool {
	if tb.bucketCapacity > 0 {
		tb.bucketCapacity--
		return true
	}
	return false
}

func (tb *TokenBucket) Reject() bool {
	return tb.bucketCapacity <= 0
}

func (tb *TokenBucket) Refill() {
	time.NewTicker(time.Second)

	if tb.bucketCapacity < tb.refillRate {
		tb.bucketCapacity++
	}
}