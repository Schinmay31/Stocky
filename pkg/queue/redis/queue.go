package redis

import (
    "context"
    "time"

    "github.com/go-redis/redis/v8"
)

// RedisQueue represents a simple Redis-backed queue
type RedisQueue struct {
    Client *redis.Client
    Ctx    context.Context
    Name   string // queue name
}

// NewQueue initializes a Redis queue
func NewQueue(client *redis.Client, ctx context.Context, name string) *RedisQueue {
    return &RedisQueue{
        Client: client,
        Ctx:    ctx,
        Name:   name,
    }
}

// Enqueue adds a job to the queue
func (q *RedisQueue) Enqueue(value string) error {
    return q.Client.LPush(q.Ctx, q.Name, value).Err()
}

// Dequeue pops a job from the queue with a timeout
func (q *RedisQueue) Dequeue(timeout time.Duration) (string, error) {
    result, err := q.Client.BRPop(q.Ctx, timeout, q.Name).Result()
    if err != nil {
        return "", err
    }

    // BRPop returns a slice [queue_name, value]
    if len(result) != 2 {
        return "", nil
    }
    return result[1], nil
}
