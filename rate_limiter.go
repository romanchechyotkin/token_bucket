package tokenbucket

import (
	"context"
	"log"
	"os"

	"github.com/romanchechyotkin/token_bucket/pkg/redis"
)

const (
	RequestRateLimiterScriptFile = "request_rate_limiter.lua"
)

var (
	requestRateLimiterScript string
)

func init() {
	requestRateLimiterScriptContent, err := os.ReadFile(RequestRateLimiterScriptFile)
	if err != nil {
		log.Fatal(err)
	}

	requestRateLimiterScript = string(requestRateLimiterScriptContent)
}

type RateLimiter struct {
	redisClient *redis.Client
}

func NewRateLimiter(ctx context.Context, redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{
		redisClient: redisClient,
	}
}
