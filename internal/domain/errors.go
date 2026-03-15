package domain

import "errors"

var (
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrInvalidAlgorithm  = errors.New("invalid algorithm") 
	ErrRuleNotFound      = errors.New("rule not found") 
	ErrInvalidRule       = errors.New("invalid rule configuration") 
)
