package appcache

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"goravel/app/facades"
)

// Store defines a pluggable cache & atomic counter backend (memory or redis).
type Store interface {
	DriverName() string
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	DeleteByPrefix(ctx context.Context, prefix string) error
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)
}

var (
	mu             sync.RWMutex
	defaultStore   Store = NewMemoryStore()
	rateLimitStore Store = defaultStore
	redisClient    *redis.Client
)

// InitFromEnv initializes default cache and rate-limit stores based on .env configuration.
func InitFromEnv() {
	cfg := facades.Config()
	cacheDriver := strings.ToLower(cfg.Env("CACHE_STORE", "memory").(string))
	rlDriver := strings.ToLower(cfg.Env("RATE_LIMIT_DRIVER", cacheDriver).(string))
	sessionDriver := strings.ToLower(cfg.Env("SESSION_DRIVER", "file").(string))

	needRedis := cacheDriver == "redis" || rlDriver == "redis" || sessionDriver == "redis"
	var rc *redis.Client
	if needRedis {
		host := cfg.Env("REDIS_HOST", "127.0.0.1").(string)
		port := fmt.Sprint(cfg.Env("REDIS_PORT", "6379"))
		pass := cfg.Env("REDIS_PASSWORD", "").(string)
		db := cfg.GetInt("redis.db", 0)
		rc = redis.NewClient(&redis.Options{
			Addr:     host + ":" + port,
			Password: pass,
			DB:       db,
		})
	}

	prefix := cfg.Env("REDIS_PREFIX", "singleadmin:").(string)
	mem := NewMemoryStore()

	mu.Lock()
	defer mu.Unlock()
	redisClient = rc

	if cacheDriver == "redis" && rc != nil {
		defaultStore = NewRedisStore(rc, prefix)
	} else {
		defaultStore = mem
	}

	if rlDriver == "redis" && rc != nil {
		rateLimitStore = NewRedisStore(rc, prefix+"rl:")
	} else {
		rateLimitStore = mem
	}
}

func Default() Store {
	mu.RLock()
	defer mu.RUnlock()
	return defaultStore
}

func RateLimitStore() Store {
	mu.RLock()
	defer mu.RUnlock()
	return rateLimitStore
}

func RedisClient() *redis.Client {
	mu.RLock()
	defer mu.RUnlock()
	return redisClient
}

// --- MemoryStore ---

type memItem struct {
	val       string
	count     int64
	expiresAt time.Time
}

type MemoryStore struct {
	mu    sync.Mutex
	items map[string]*memItem
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{items: make(map[string]*memItem)}
}

func (m *MemoryStore) DriverName() string { return "memory" }

func (m *MemoryStore) Get(_ context.Context, key string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[key]
	if !ok || (!it.expiresAt.IsZero() && time.Now().After(it.expiresAt)) {
		delete(m.items, key)
		return "", false
	}
	return it.val, true
}

func (m *MemoryStore) Set(_ context.Context, key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	m.items[key] = &memItem{val: value, expiresAt: exp}
	return nil
}

func (m *MemoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
	return nil
}

func (m *MemoryStore) DeleteByPrefix(_ context.Context, prefix string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k := range m.items {
		if strings.HasPrefix(k, prefix) {
			delete(m.items, k)
		}
	}
	return nil
}

func (m *MemoryStore) Increment(_ context.Context, key string, window time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	it, ok := m.items[key]
	if !ok || now.After(it.expiresAt) {
		it = &memItem{count: 0, expiresAt: now.Add(window)}
		m.items[key] = it
	}
	it.count++
	return it.count, nil
}

// --- RedisStore ---

type RedisStore struct {
	client *redis.Client
	prefix string
}

func NewRedisStore(client *redis.Client, prefix string) *RedisStore {
	return &RedisStore{client: client, prefix: prefix}
}

func (r *RedisStore) DriverName() string { return "redis" }

func (r *RedisStore) Get(ctx context.Context, key string) (string, bool) {
	val, err := r.client.Get(ctx, r.prefix+key).Result()
	if err != nil {
		return "", false
	}
	return val, true
}

func (r *RedisStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, r.prefix+key, value, ttl).Err()
}

func (r *RedisStore) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, r.prefix+key).Err()
}

func (r *RedisStore) DeleteByPrefix(ctx context.Context, prefix string) error {
	iter := r.client.Scan(ctx, 0, r.prefix+prefix+"*", 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if len(keys) > 0 {
		return r.client.Del(ctx, keys...).Err()
	}
	return iter.Err()
}

func (r *RedisStore) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	fullKey := r.prefix + key
	count, err := r.client.Incr(ctx, fullKey).Result()
	if err != nil {
		return 0, err
	}
	if count == 1 {
		_ = r.client.Expire(ctx, fullKey, window).Err()
	}
	return count, nil
}
