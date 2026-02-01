package limiter

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// CheckResult holds the outcome of a rate limit check.
type CheckResult struct {
	Allowed      bool  `json:"allowed"`
	Remaining    int64 `json:"remaining"`
	RetryAfterMs int64 `json:"retry_after_ms"`
	ResetAt      int64 `json:"reset_at"`
}

// RateLimiter performs distributed rate limiting backed by Redis.
type RateLimiter struct {
	client   *redis.Client
	script   *redis.Script
	windowMS int64
	limit    int64
}

// New creates a RateLimiter with the given Redis client and configuration.
func New(client *redis.Client, windowMS, limit int64) *RateLimiter {
	return &RateLimiter{
		client:   client,
		script:   redis.NewScript(slidingWindowScript),
		windowMS: windowMS,
		limit:    limit,
	}
}

// Check evaluates whether the given key is within the rate limit.
// On any Redis error it fails open (returns allowed=true).
func (rl *RateLimiter) Check(ctx context.Context, key string) CheckResult {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()

	nowMS := time.Now().UnixMilli()
	fullKey := fmt.Sprintf("ratelimit:%s", key)

	result, err := rl.script.Run(ctx, rl.client, []string{fullKey},
		rl.windowMS, rl.limit, nowMS,
	).Int64Slice()

	if err != nil {
		log.Printf("[CRITICAL] rate limiter redis error: %v — failing open", err)
		return CheckResult{
			Allowed:      true,
			Remaining:    rl.limit,
			RetryAfterMs: 0,
			ResetAt:      nowMS + rl.windowMS,
		}
	}

	allowed := result[0] == 1
	remaining := result[1]
	retryAfterMs := result[2]

	return CheckResult{
		Allowed:      allowed,
		Remaining:    remaining,
		RetryAfterMs: retryAfterMs,
		ResetAt:      nowMS + rl.windowMS,
	}
}
