package middleware

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"
)

type memoryBucket struct {
	count     int
	expiresAt time.Time
}

type memoryRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]memoryBucket
}

func newMemoryRateLimiter() *memoryRateLimiter {
	return &memoryRateLimiter{buckets: make(map[string]memoryBucket)}
}

func (m *memoryRateLimiter) allow(key string, limit int, window time.Duration) bool {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.buckets) > 4096 {
		for k, b := range m.buckets {
			if now.After(b.expiresAt) {
				delete(m.buckets, k)
			}
		}
	}

	b, exists := m.buckets[key]
	if !exists || now.After(b.expiresAt) {
		m.buckets[key] = memoryBucket{count: 1, expiresAt: now.Add(window)}
		return true
	}
	if b.count >= limit {
		return false
	}
	b.count++
	m.buckets[key] = b
	return true
}

func RateLimitMiddleware(redisClient *redis.Client, cfg config.RateLimitConfig) gin.HandlerFunc {
	fallback := newMemoryRateLimiter()

	return func(c *gin.Context) {
		if cfg.Requests <= 0 || cfg.Duration <= 0 {
			c.Next()
			return
		}

		// Use IP and route path as the rate limit key.
		key := fmt.Sprintf("rate_limit:%s:%s", c.ClientIP(), c.Request.URL.Path)

		// Fall back to in-memory fixed-window limiter when Redis is not configured.
		if redisClient == nil {
			if !fallback.allow(key, cfg.Requests, cfg.Duration) {
				response.TooManyRequests(c, "Too many requests, please try again later")
				c.Abort()
				return
			}
			c.Next()
			return
		}

		ctx := context.Background()

		// Get current count
		count, err := redisClient.Get(ctx, key).Int()
		if err != nil && err != redis.Nil {
			// Redis error, allow request but log it
			logger.Warning("Rate limit check failed: ", err)
			c.Next()
			return
		}

		if count >= cfg.Requests {
			response.TooManyRequests(c, "Too many requests, please try again later")
			c.Abort()
			return
		}

		// Increment count
		pipe := redisClient.TxPipeline()
		pipe.Incr(ctx, key)
		pipe.Expire(ctx, key, cfg.Duration)
		_, err = pipe.Exec(ctx)
		if err != nil {
			// Redis error, allow request but log it
			logger.Warning("Rate limit increment failed: ", err)
			c.Next()
			return
		}

		c.Next()
	}
}
