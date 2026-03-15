package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type SlidingWindow struct {
	redis *redis.Client
}


func NewSlidingWindow(redis *redis.Client) *SlidingWindow {
	return &SlidingWindow{redis: redis}
}


func(sw *SlidingWindow) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	now := time.Now().UnixNano()
	windowStart := now - window.Nanoseconds()

	// Lua script for atomic sliding window check
	script := `
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window_start = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		
		-- Remove old entries
		redis.call('ZREMRANGEBYSCORE', key, 0, window_start)
		
		-- Count current requests in window
		local count = redis.call('ZCARD', key)
		
		if count < limit then
			-- Add current request
			redis.call('ZADD', key, now, now)
			redis.call('EXPIRE', key, 60)
			return 1
		else
			return 0
		end
	`

	result, err := sw.redis.Eval(ctx, script, []string{key}, limit, windowStart, now).Int()
	if err != nil {
		return false,err
	}

	return result == 1, nil
}