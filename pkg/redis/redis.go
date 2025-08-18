package redis

import (
	"context"
	"net"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Host     string
	Port     string
	Password string
}

type Client struct {
	*redis.Client
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(cfg.Host, cfg.Port),
		Password: cfg.Password,
	})

	client := Client{
		redisClient,
	}

	return &client, client.Ping(ctx).Err()
}
