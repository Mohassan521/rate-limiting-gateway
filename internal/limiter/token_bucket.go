package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenBucket struct {
	redis *redis.Client
}

func NewTokenBucket(redis *redis.Client) *TokenBucket {
	return &TokenBucket{redis: redis}
}


func(tb *TokenBucket) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	now := time.Now().Unix()

	// Lua script for atomic token bucket check
	script := `
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		
		local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
		local tokens = tonumber(bucket[1])
		local last_refill = tonumber(bucket[2])
		
		-- Initialize if new
		if tokens == nil then
			tokens = limit
			last_refill = now
		end
		
		-- Refill tokens based on time passed
		local time_passed = now - last_refill
		local refill_amount = math.floor(time_passed * limit / window)
		
		tokens = math.min(limit, tokens + refill_amount)
		last_refill = now
		
		-- Check if token available
		if tokens >= 1 then
			tokens = tokens - 1
			redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)
			redis.call('EXPIRE', key, window)
			return 1
		else
			redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)
			redis.call('EXPIRE', key, window)
			return 0
		end
	`

	result, err := tb.redis.Eval(ctx, script, []string{key}, limit, int(window.Seconds()), now).Int()
	if err != nil {
		return false, err
	}

	return result == 1, nil
}