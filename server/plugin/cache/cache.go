package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	MaxEntryBytes    = 512 * 1024
	operationTimeout = 150 * time.Millisecond
	failureBackoff   = 5 * time.Second
	generationTTL    = 24 * time.Hour
)

type Store struct {
	client       *redis.Client
	prefix       string
	groups       singleflight.Group
	retryAt      atomic.Int64
	dirty        atomic.Bool
	invalidation sync.Mutex
}

var Default = &Store{}

func InitFromEnv() {
	raw := strings.TrimSpace(os.Getenv("REDIS_URL"))
	if raw == "" {
		return
	}
	store, err := New(raw, os.Getenv("REDIS_KEY_PREFIX"), os.Getenv("REDIS_PASSWORD"))
	if err != nil {
		log.Print("Cấu hình Redis không hợp lệ, chuyển sang dùng cơ sở dữ liệu dự phòng")
		return
	}
	Default = store
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()
	if err := store.client.Ping(ctx).Err(); err != nil {
		store.failed()
		log.Print("Redis tạm thời không dùng được, chuyển sang cơ sở dữ liệu dự phòng và tự thử lại")
	} else {
		log.Print("Bộ nhớ đệm dữ liệu công khai Redis đã được bật")
	}
}

func New(rawURL, prefix, password string) (*Store, error) {
	opts, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}
	if password != "" {
		opts.Password = password
	}
	opts.DialTimeout = operationTimeout
	opts.ReadTimeout = operationTimeout
	opts.WriteTimeout = operationTimeout
	opts.PoolTimeout = operationTimeout
	opts.ContextTimeoutEnabled = true
	opts.MaxRetries = -1
	opts.PoolSize = 8
	opts.MaxActiveConns = 8
	opts.MinIdleConns = 0
	opts.Protocol = 2
	opts.DisableIdentity = true
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		prefix = "gofilm:public:v1"
	}
	return &Store{client: redis.NewClient(opts), prefix: prefix}, nil
}

func (s *Store) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}

func Enabled() bool { return Default.client != nil }

func (s *Store) failed() {
	s.retryAt.Store(time.Now().Add(failureBackoff).UnixNano())
}

func (s *Store) available() bool {
	return s.client != nil && time.Now().UnixNano() >= s.retryAt.Load()
}

func (s *Store) generation(ctx context.Context) (string, error) {
	key := s.prefix + ":generation"
	if s.dirty.Load() {
		s.invalidation.Lock()
		if s.dirty.Load() {
			if err := s.client.Set(ctx, key, uuid.NewString(), generationTTL).Err(); err != nil {
				s.invalidation.Unlock()
				return "", err
			}
			s.dirty.Store(false)
		}
		s.invalidation.Unlock()
	}
	generation, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		if err = s.client.SetNX(ctx, key, uuid.NewString(), generationTTL).Err(); err != nil {
			return "", err
		}
		return s.client.Get(ctx, key).Result()
	}
	return generation, err
}

func Invalidate() { Default.Invalidate() }

func (s *Store) Invalidate() {
	if s.client == nil {
		return
	}
	s.invalidation.Lock()
	defer s.invalidation.Unlock()
	s.dirty.Store(true)
	if !s.available() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()
	if err := s.client.Set(ctx, s.prefix+":generation", uuid.NewString(), generationTTL).Err(); err != nil {
		s.failed()
		return
	}
	s.dirty.Store(false)
}

func Remember[T any](key string, ttl time.Duration, load func() (T, error)) (T, error) {
	return remember(Default, key, ttl, load)
}

func remember[T any](s *Store, key string, ttl time.Duration, load func() (T, error)) (T, error) {
	if !s.available() || ttl <= 0 {
		return load()
	}
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	generation, err := s.generation(ctx)
	cancel()
	if err != nil {
		s.failed()
		return load()
	}
	fullKey := s.prefix + ":" + generation + ":" + key
	var hit *T
	data, err, _ := s.groups.Do(fullKey, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
		raw, err := s.client.Get(ctx, fullKey).Bytes()
		cancel()
		if err == nil && len(raw) <= MaxEntryBytes {
			var value T
			if json.Unmarshal(raw, &value) == nil {
				hit = &value
				return raw, nil
			}
		}
		if err != nil && !errors.Is(err, redis.Nil) {
			s.failed()
		}
		value, err := load()
		if err != nil {
			return nil, err
		}
		raw, err = json.Marshal(value)
		if err != nil {
			return nil, err
		}
		if len(raw) <= MaxEntryBytes && s.available() {
			ctx, cancel = context.WithTimeout(context.Background(), operationTimeout)
			jitter := time.Duration(time.Now().UnixNano() % int64(ttl/10+1))
			err = s.client.Set(ctx, fullKey, raw, ttl+jitter).Err()
			cancel()
			if err != nil {
				s.failed()
			}
		}
		return raw, nil
	})
	var value T
	if err != nil {
		return value, err
	}
	if hit != nil {
		return *hit, nil
	}
	return value, json.Unmarshal(data.([]byte), &value)
}
