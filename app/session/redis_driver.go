package appsession

import (
	"context"
	"errors"
	"time"

	contractssession "github.com/goravel/framework/contracts/session"
	"github.com/redis/go-redis/v9"
)

// RedisDriver implements Goravel's contracts/session.Driver backed by Redis for multi-replica deployments.
type RedisDriver struct {
	client   *redis.Client
	prefix   string
	lifetime time.Duration
}

func NewRedisDriver(addr, password string, db int, prefix string, lifetimeMinutes int) contractssession.Driver {
	if lifetimeMinutes <= 0 {
		lifetimeMinutes = 120
	}
	if prefix == "" {
		prefix = "singleadmin:sess:"
	}
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisDriver{
		client:   client,
		prefix:   prefix,
		lifetime: time.Duration(lifetimeMinutes) * time.Minute,
	}
}

func (d *RedisDriver) Close() error {
	return d.client.Close()
}

func (d *RedisDriver) Destroy(id string) error {
	return d.client.Del(context.Background(), d.prefix+id).Err()
}

func (d *RedisDriver) Gc(_ int) error {
	// Redis handles expiration natively via key TTL.
	return nil
}

func (d *RedisDriver) Open(_, _ string) error {
	return nil
}

func (d *RedisDriver) Read(id string) (string, error) {
	val, err := d.client.Get(context.Background(), d.prefix+id).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

func (d *RedisDriver) Write(id string, data string) error {
	return d.client.Set(context.Background(), d.prefix+id, data, d.lifetime).Err()
}
