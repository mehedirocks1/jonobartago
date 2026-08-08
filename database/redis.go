package database

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"jonobarta/config"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	Client *redis.Client
}

func InitRedis(cfg *config.Config) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: "",
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("[Redis] Warning: connection failed (%v). Running without Redis cache.", err)
		return &RedisClient{Client: nil}, nil
	}

	log.Println("[Redis] Connected successfully to:", cfg.RedisAddr)
	return &RedisClient{Client: rdb}, nil
}

func (r *RedisClient) GetJSON(ctx context.Context, key string, dest interface{}) bool {
	if r == nil || r.Client == nil {
		return false
	}
	val, err := r.Client.Get(ctx, key).Result()
	if err != nil {
		return false
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return false
	}

	return true
}

func (r *RedisClient) SetJSON(ctx context.Context, key string, val interface{}, ttl time.Duration) error {
	if r == nil || r.Client == nil {
		return nil
	}
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return r.Client.Set(ctx, key, data, ttl).Err()
}

func (r *RedisClient) DelKey(ctx context.Context, key string) error {
	if r == nil || r.Client == nil {
		return nil
	}
	return r.Client.Del(ctx, key).Err()
}

func (r *RedisClient) InvalidatePattern(ctx context.Context, pattern string) error {
	if r == nil || r.Client == nil {
		return nil
	}
	iter := r.Client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := r.Client.Del(ctx, iter.Val()).Err(); err != nil {
			log.Printf("[Redis] Failed to delete key %s: %v\n", iter.Val(), err)
		}
	}
	return iter.Err()
}
