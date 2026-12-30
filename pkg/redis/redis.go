package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Config Redis 连接配置。
type Config struct {
	Addr     string
	Password string
	DB       int
}

var (
	mu     sync.RWMutex
	client *goredis.Client
)

// Init 连接并 Ping Redis。
func Init(cfg Config) error {
	if cfg.Addr == "" {
		return fmt.Errorf("redis addr is required")
	}

	c := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return fmt.Errorf("ping redis: %w", err)
	}

	mu.Lock()
	if client != nil {
		_ = client.Close()
	}
	client = c
	mu.Unlock()
	return nil
}

// Client 返回已初始化的客户端；未初始化时返回 nil。
func Client() *goredis.Client {
	mu.RLock()
	defer mu.RUnlock()
	return client
}

// Ping 探测 Redis 连通性。
func Ping(ctx context.Context) error {
	c := Client()
	if c == nil {
		return fmt.Errorf("redis not initialized")
	}
	return c.Ping(ctx).Err()
}

// Close 关闭 Redis 连接。
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		return nil
	}
	err := client.Close()
	client = nil
	return err
}

func Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return Client().Set(ctx, key, value, expiration).Err()
}

func Get(ctx context.Context, key string) (string, error) {
	return Client().Get(ctx, key).Result()
}

func Del(ctx context.Context, keys ...string) error {
	return Client().Del(ctx, keys...).Err()
}

func Exists(ctx context.Context, keys ...string) (int64, error) {
	return Client().Exists(ctx, keys...).Result()
}

func Expire(ctx context.Context, key string, expiration time.Duration) error {
	return Client().Expire(ctx, key, expiration).Err()
}
