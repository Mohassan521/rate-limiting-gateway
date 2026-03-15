package domain

import "time"

// algorithm types
const (
	TokenBucket = "token_bucket"
	SlidingWindow = "sliding_window"
)

// ratelimitrule defines rate limiting configuration for a specific route or service
type RateLimitRule struct {
	ID string `json:"id"`
	Route string `json:"route"`
	Algorithm string `json:"algorithm"`
	Limit int `json:"limit"`
	Window time.Duration `json:"window"` // time window
	PerIP bool `json:"per_ip"`
	PerUser bool `json:"per_user"`
	Enabled bool `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

// createrulerequest for admin API
type CreateRuleRequest struct {
	Route string `json:"route"`
	Algorithm string `json:"algorithm"`
	Limit int `json:"limit"`
	Window time.Duration `json:"window"`
	PerIP bool `json:"per_ip"`
	PerUser bool `json:"per_user"`
}