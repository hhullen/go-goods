package redislimiter

import (
	"context"

	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

//go:generate mockgen -destination=redis_limiter_mock.go -package=redislimiter . ILimiter

type ILimiter interface {
	Allow(ctx context.Context, key string, limit redis_rate.Limit) (*redis_rate.Result, error)
}

type RedisRateLimiter struct {
	limiter ILimiter
}

func NewRedisRateLimiter(r *redis.Client) *RedisRateLimiter {
	limiter := redis_rate.NewLimiter(r)
	return buildRedisRateLimiter(limiter)
}

func buildRedisRateLimiter(l ILimiter) *RedisRateLimiter {
	return &RedisRateLimiter{
		limiter: l,
	}
}

func (rl *RedisRateLimiter) Allow(ctx context.Context, key string, perSecond int) (bool, error) {
	res, err := rl.limiter.Allow(ctx, key, redis_rate.PerSecond(perSecond))
	if err != nil {
		return false, err
	}
	return res.Allowed > 0, nil
}
