package api

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"eerouter/internal/store"
)

// SessionStore persists admin login sessions. Standard mode uses Redis so
// sessions survive restarts and work across instances; lite mode uses process
// memory (sessions are cleared on restart).
type SessionStore interface {
	Create(ctx context.Context, token, username string, ttl time.Duration) error
	// Get returns the username for token, or store.ErrNotFound when missing/expired.
	Get(ctx context.Context, token string) (string, error)
	Delete(ctx context.Context, token string) error
	// Ping checks the backing store for the health endpoint.
	Ping(ctx context.Context) error
}

type redisSessionStore struct {
	rdb    *redis.Client
	prefix string
}

// NewRedisSessionStore returns a SessionStore backed by Redis.
func NewRedisSessionStore(rdb *redis.Client, prefix string) SessionStore {
	return &redisSessionStore{rdb: rdb, prefix: prefix}
}

func (s *redisSessionStore) key(token string) string { return s.prefix + "session:" + token }

func (s *redisSessionStore) Create(ctx context.Context, token, username string, ttl time.Duration) error {
	return s.rdb.Set(ctx, s.key(token), username, ttl).Err()
}

func (s *redisSessionStore) Get(ctx context.Context, token string) (string, error) {
	v, err := s.rdb.Get(ctx, s.key(token)).Result()
	if errors.Is(err, redis.Nil) {
		return "", store.ErrNotFound
	}
	return v, err
}

func (s *redisSessionStore) Delete(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, s.key(token)).Err()
}

func (s *redisSessionStore) Ping(ctx context.Context) error {
	return s.rdb.Ping(ctx).Err()
}

type memorySession struct {
	username string
	expires  time.Time
}

type memorySessionStore struct {
	mu      sync.Mutex
	entries map[string]memorySession
}

// NewMemorySessionStore returns a process-local SessionStore for lite mode.
func NewMemorySessionStore() SessionStore {
	return &memorySessionStore{entries: make(map[string]memorySession)}
}

func (s *memorySessionStore) Create(_ context.Context, token, username string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, v := range s.entries {
		if !now.Before(v.expires) {
			delete(s.entries, k)
		}
	}
	s.entries[token] = memorySession{username: username, expires: now.Add(ttl)}
	return nil
}

func (s *memorySessionStore) Get(_ context.Context, token string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.entries[token]
	if !ok {
		return "", store.ErrNotFound
	}
	if !time.Now().Before(v.expires) {
		delete(s.entries, token)
		return "", store.ErrNotFound
	}
	return v.username, nil
}

func (s *memorySessionStore) Delete(_ context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, token)
	return nil
}

func (s *memorySessionStore) Ping(_ context.Context) error { return nil }

var _ SessionStore = (*redisSessionStore)(nil)
var _ SessionStore = (*memorySessionStore)(nil)
