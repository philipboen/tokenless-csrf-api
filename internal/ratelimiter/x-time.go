package ratelimiter

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type XTimeRateLimiter struct {
	clients map[string]*rate.Limiter
	mu      sync.RWMutex
	rate    rate.Limit
	burst   int
}

func NewXTimeRateLimiter(r rate.Limit, b int) *XTimeRateLimiter {
	limiter := &XTimeRateLimiter{
		clients: make(map[string]*rate.Limiter),
		rate:    r,
		burst:   b,
	}

	go func() {
		for range time.Tick(1 * time.Hour) {
			limiter.mu.Lock()
			limiter.clients = make(map[string]*rate.Limiter)
			limiter.mu.Unlock()
		}
	}()

	return limiter
}

func (l *XTimeRateLimiter) Allow(ctx context.Context, ip string) (bool, error) {
	l.mu.RLock()
	limiter, exists := l.clients[ip]
	l.mu.RUnlock()

	if !exists {
		l.mu.Lock()
		limiter = rate.NewLimiter(l.rate, l.burst)
		l.clients[ip] = limiter
		l.mu.Unlock()
	}

	return limiter.Allow(), nil
}
