package storage

import "time"

type RateLimiter struct {
	MinDelay time.Duration
}

func NewRateLimiter(minMs int) *RateLimiter {
	return &RateLimiter{
		MinDelay: time.Duration(minMs) * time.Millisecond,
	}
}

func (r *RateLimiter) Wait() {
	time.Sleep(r.MinDelay)
}
