package redis

import (
	"context"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisQueue represents a simple Redis-backed queue
type RedisQueue struct {
    Client *redis.Client
    Name   string // queue name
}

// NewQueue initializes a Redis queue
func NewQueue(client *redis.Client, name string) *RedisQueue {
    return &RedisQueue{
        Client: client,
        Name:   name,
    }
}

// Enqueue adds a new job to the queue
func (q *RedisQueue) Enqueue(ctx context.Context, value string) error {
    return q.Client.RPush(ctx, q.Name, value).Err()
}

// Dequeue removes and returns a job from the queue with a timeout
func (q *RedisQueue) Dequeue(ctx context.Context, timeout time.Duration) (string, error) {
    // Respect provided context but apply a timeout
    ctxWithTimeout, cancel := context.WithTimeout(ctx, timeout)
    defer cancel()

    result, err := q.Client.BRPop(ctxWithTimeout, timeout, q.Name).Result()

    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            return "", redis.Nil // means queue empty
        }
        return "", err
    }

    if len(result) != 2 {
        return "", redis.Nil
    }

    return result[1], nil
}
