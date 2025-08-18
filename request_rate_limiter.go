package tokenbucket

import (
	"context"
	"log"
	"strings"
	"time"
)

const (
	// ReplenishRate how many requests per second do you want a user to be allowed to do?
	ReplenishRate = 100
	// Capacity how much bursting do you want to allow?
	Capacity = 5 * ReplenishRate
)

func (limiter *RateLimiter) CheckRequestRateLimiter(ctx context.Context, id string) (bool, int64, error) {
	prefix := limiter.getPrefixForRequestRateLimiter(id)

	keys := []string{prefix + ".tokens", prefix + ".timestamp"}

	args := []any{ReplenishRate, Capacity, time.Now().Unix(), 1}

	res, err := limiter.redisClient.Eval(ctx, requestRateLimiterScript, keys, args...).Result()
	if err != nil {
		log.Println(err)
		return false, 0, err
	}

	values, ok := res.([]interface{})
	if !ok {
		return false, 0, nil
	}

	if len(values) == 0 {
		return false, 0, nil
	}

	allowed := values[0]
	if allowed == nil {
		return false, 0, nil
	}

	return allowed.(int64) != 0, values[1].(int64), nil
}

func (limiter *RateLimiter) getPrefixForRequestRateLimiter(id string) string {
	b := strings.Builder{}

	b.WriteString("request_rate_limiter.")
	b.WriteString(id)

	return b.String()
}
