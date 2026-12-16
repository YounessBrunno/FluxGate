package shaping

import (
	"fmt"
	"time"
	"context"
)

type TokenBucket struct {
	bucket chan struct{}
	bucketCapacity int
	refillRate     int
}

func NewTokenBucket(bucketCapacity int, refillRate int) (*TokenBucket, error) {
    if bucketCapacity <= 0 {
		return nil, fmt.Errorf("bucketCapacity must be greater than 0")
	}

	if refillRate <= 0 {
		return nil, fmt.Errorf("refillRate must be greater than 0")
	}

    tb := &TokenBucket{
		bucket: make(chan struct{}, bucketCapacity),
		bucketCapacity: bucketCapacity,
		refillRate: refillRate,
	}

	for range bucketCapacity {
		tb.bucket <- struct{}{}
	}


	return tb, nil
}

func (tb *TokenBucket) Allow() bool {
	select {
	case <-tb.bucket:
		return true
	default:
		return false
	}
}


func (tb *TokenBucket) Refill(ctx context.Context){
	ticker := time.NewTicker(1 * time.Second)
	
	defer ticker.Stop()

	for {
		select {
		 case <-ctx.Done():
			return 

		case <-ticker.C:
			
		refill: 
		 for i := 0; i < tb.refillRate; i++ {
			select {
			case tb.bucket <- struct{}{}:
	
			default: 

			   break refill
			}
		 }
	  }
    }
}
