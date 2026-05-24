package strategy

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type RedisStrategy struct {
	client *redis.Client
	key    string
}

func NewRedisStrategy(addr, key string) *RedisStrategy {
	return &RedisStrategy{
		client: redis.NewClient(&redis.Options{Addr: addr}),
		key:    key,
	}
}

func (s *RedisStrategy) Send(record map[string]string) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return s.client.RPush(context.Background(), s.key, data).Err()
}

func (s *RedisStrategy) Close() error {
	return s.client.Close()
}
