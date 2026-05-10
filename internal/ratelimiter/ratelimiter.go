package ratelimiter

import "context"

type RateLimiter interface {
	Allow(ctx context.Context, ip string) (bool, error)
}
