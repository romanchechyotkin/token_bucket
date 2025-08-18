package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	tokenbucket "github.com/romanchechyotkin/token_bucket"
	"github.com/romanchechyotkin/token_bucket/pkg/redis"
)

func main() {
	ctx := context.Background()
	redisClient, err := redis.New(ctx, redis.Config{
		Host: "localhost",
		Port: "6379",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()

	limiter := tokenbucket.NewRateLimiter(ctx, redisClient)

	rand.New(rand.NewSource(time.Now().UnixNano()))

	id := rand.Intn(1000000)

	for i := 0; i < tokenbucket.Capacity; i++ {
		allowed, tokensLeft, err := limiter.CheckRequestRateLimiter(ctx, fmt.Sprint(id))
		if err != nil {
			log.Println(err)
			continue
		}

		log.Printf("tokens left=%d; allowed=%t\n", tokensLeft, allowed)
	}

	allowed, _, err := limiter.CheckRequestRateLimiter(ctx, fmt.Sprint(id))
	if !allowed {
		log.Println("not allowed")
	}

	time.Sleep(time.Second)

	for i := 0; i < tokenbucket.ReplenishRate; i++ {
		allowed, tokensLeft, _ := limiter.CheckRequestRateLimiter(ctx, fmt.Sprint(id))
		log.Printf("tokens left=%d; allowed=%t\n", tokensLeft, allowed)
	}

	log.Println(limiter.CheckRequestRateLimiter(ctx, fmt.Sprint(id)))
}
