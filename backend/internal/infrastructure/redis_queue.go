package infrastructure

import (
	"context"
	"time"

	"asset-management/internal/domain"

	"github.com/redis/go-redis/v9"
)

type redisQueue struct {
	client *redis.Client
}

func NewRedisQueue(client *redis.Client) domain.QueueService {
	return &redisQueue{client: client}
}

func (q *redisQueue) Enqueue(ctx context.Context, queue string, data []byte) error {
	return q.client.LPush(ctx, queue, data).Err()
}

func (q *redisQueue) Dequeue(ctx context.Context, queue string) (string, error) {
	result, err := q.client.BRPop(ctx, 5*time.Second, queue).Result()
	if err != nil {
		return "", err
	}
	return result[1], nil
}
