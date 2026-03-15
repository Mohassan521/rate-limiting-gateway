package middleware

import (
	"Mohassan521/rate-limiting-gateway/internal/domain"
	"Mohassan521/rate-limiting-gateway/internal/limiter"
	"Mohassan521/rate-limiting-gateway/internal/storage"
	"fmt"
	"net"
	"net/http"
	"strings"
)

type RateLimitMiddleware struct {
	ruleStore     *storage.RuleStore
	tokenBucket   limiter.RateLimiter
	slidingWindow limiter.RateLimiter
}

func NewRateLimitMiddleware(ruleStore *storage.RuleStore, tb, sw limiter.RateLimiter) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		ruleStore:     ruleStore,
		tokenBucket:   tb,
		slidingWindow: sw,
	}
}

func (m *RateLimitMiddleware) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		fmt.Printf("🔍 Checking route: %s\n", r.URL.Path)

		// Skip rate limiting for admin routes
		if strings.HasPrefix(r.URL.Path, "/admin") {
			fmt.Printf("✅ Admin route, skipping rate limit\n")
			next.ServeHTTP(w, r)
			return
		}

		rule, err := m.ruleStore.GetRule(ctx, r.URL.Path)
		if err == domain.ErrRuleNotFound {
			fmt.Printf("✅ No rule found, allowing\n")
			next.ServeHTTP(w, r)
			return
		}
		if err != nil {
			fmt.Printf("❌ Error fetching rule: %v\n", err)
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		fmt.Printf("📋 Rule found: limit=%d, window=%v, algorithm=%s\n",
			rule.Limit, rule.Window, rule.Algorithm)

		if !rule.Enabled {
			fmt.Printf("✅ Rule disabled, allowing\n")
			next.ServeHTTP(w, r)
			return
		}

		key := m.buildKey(r, rule)
		fmt.Printf("🔑 Rate limit key: %s\n", key)

		var allowed bool
		switch rule.Algorithm {
		case domain.TokenBucket:
			allowed, err = m.tokenBucket.Allow(ctx, key, rule.Limit, rule.Window)
			fmt.Printf("🪣 Token bucket result: allowed=%v, err=%v\n", allowed, err)
		case domain.SlidingWindow:
			allowed, err = m.slidingWindow.Allow(ctx, key, rule.Limit, rule.Window)
			fmt.Printf("🪟 Sliding window result: allowed=%v, err=%v\n", allowed, err)
		}

		if err != nil {
			fmt.Printf("❌ Rate limit check error: %v\n", err)
			http.Error(w, "Rate limit check failed", http.StatusInternalServerError)
			return
		}

		if !allowed {
			fmt.Printf("🚫 BLOCKED! Rate limit exceeded\n")
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		fmt.Printf("✅ ALLOWED! Request passing through\n")
		next.ServeHTTP(w, r)
	})
}

func (m *RateLimitMiddleware) buildKey(r *http.Request, rule *domain.RateLimitRule) string {
	parts := []string{"rateLimit", rule.Route}

	if rule.PerIP {
		ip := m.getIP(r)
		parts = append(parts, ip)
	}

	if rule.PerUser {
		// Get user ID from context (set by auth middleware)
		userID := r.Context().Value("user_id")
		if userID != nil {
			parts = append(parts, fmt.Sprintf("%v", userID))
		}
	}

	return strings.Join(parts, ":")
}

func (m *RateLimitMiddleware) getIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
