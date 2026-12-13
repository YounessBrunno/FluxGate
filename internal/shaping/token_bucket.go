package shaping


type TokenBucket struct {
	tokens         int
	refillRate     int
}


func NewTokenBucket(maxTokens int, refillRate int) *TokenBucket {
	return &TokenBucket{
		tokens: maxTokens,
		refillRate: refillRate,
	}
}

func (tb *TokenBucket) Allow() bool {
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

func (tb *TokenBucket) Reject() bool {
	return tb.tokens <= 0
}

