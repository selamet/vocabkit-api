package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type windowEntry struct {
	mu      sync.Mutex
	count   int
	resetAt time.Time
}

type rateLimiter struct {
	entries sync.Map
	limit   int
	window  time.Duration
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{limit: limit, window: window}
	go rl.cleanup()
	return rl
}

func (rl *rateLimiter) allow(key string) (bool, time.Duration) {
	now := time.Now()
	val, _ := rl.entries.LoadOrStore(key, &windowEntry{resetAt: now.Add(rl.window)})
	e := val.(*windowEntry)

	e.mu.Lock()
	defer e.mu.Unlock()

	if now.After(e.resetAt) {
		e.count = 0
		e.resetAt = now.Add(rl.window)
	}

	if e.count >= rl.limit {
		return false, time.Until(e.resetAt)
	}
	e.count++
	return true, 0
}

// cleanup removes expired entries every window duration to prevent unbounded growth.
func (rl *rateLimiter) cleanup() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		rl.entries.Range(func(k, v any) bool {
			e := v.(*windowEntry)
			e.mu.Lock()
			expired := now.After(e.resetAt)
			e.mu.Unlock()
			if expired {
				rl.entries.Delete(k)
			}
			return true
		})
	}
}

var (
	ipLimiter   = newRateLimiter(100, time.Minute)
	userLimiter = newRateLimiter(300, time.Minute)
)

// IPRateLimit limits to 100 req/min per client IP (for public routes).
func IPRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retryAfter := ipLimiter.allow(c.ClientIP())
		if !ok {
			c.Header("Retry-After", retryAfter.String())
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}

// UserRateLimit limits to 300 req/min per authenticated userID.
func UserRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == "" {
			c.Next()
			return
		}
		ok, retryAfter := userLimiter.allow(userID)
		if !ok {
			c.Header("Retry-After", retryAfter.String())
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}
