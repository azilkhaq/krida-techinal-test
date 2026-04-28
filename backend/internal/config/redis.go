package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedis(cfg RedisConfig) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
	})

	for i := 0; i < 10; i++ {
		if err := client.Ping(context.Background()).Err(); err == nil {
			return client
		}
		log.Printf("waiting for redis... attempt %d/10", i+1)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("failed to connect redis")
	return nil
}
