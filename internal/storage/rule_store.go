package storage

import (
	"Mohassan521/rate-limiting-gateway/internal/domain"
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type RuleStore struct {
	redis *redis.Client
}

func NewRuleStore(redis *redis.Client) *RuleStore {
	return &RuleStore{redis: redis}
}


func(rs *RuleStore) SaveRule(ctx context.Context, rule *domain.RateLimitRule) error{
	data, err := json.Marshal(rule)
	if err != nil {
		return fmt.Errorf("failed to marshal rule: %w", err)
	}
	
	key := fmt.Sprintf("rule:%s", rule.Route)
	return rs.redis.Set(ctx, key, data, 0).Err()
}


func(rs *RuleStore) GetRule(ctx context.Context, route string) (*domain.RateLimitRule, error) {
	key := fmt.Sprintf("rule:%s", route)
	data, err := rs.redis.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, domain.ErrRuleNotFound
	}
	if err != nil {
		return nil, err
	}

	var rule domain.RateLimitRule
	if err := json.Unmarshal(data, &rule); err != nil {
		return nil, err
	}
	
	return &rule, nil
}

func(rs *RuleStore) GetAllRules(ctx context.Context) ([]*domain.RateLimitRule, error) {
	keys, err := rs.redis.Keys(ctx, "rule:*").Result()
	if err != nil {
		return nil, err
	}

	rules := make([]*domain.RateLimitRule, 0, len(keys))

	for _, key := range keys {
		data, err := rs.redis.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}
		
		var rule domain.RateLimitRule
		if err := json.Unmarshal(data, &rule); err != nil {
			continue
		}
		rules = append(rules, &rule)
	}

	return rules, nil
}


func(rs *RuleStore) DeleteRule(ctx context.Context, route string) error {
	key := fmt.Sprintf("rule:%s", route)
	return rs.redis.Del(ctx, key).Err()
}