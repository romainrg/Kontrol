package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type ipLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func RateLimit(rps float64, burst int) func(http.Handler) http.Handler {
	var (
		mu       sync.Mutex
		limiters sync.Map
	)

	// Periodic cleanup of stale entries every 3 minutes
	go func() {
		for {
			time.Sleep(3 * time.Minute)
			mu.Lock()
			limiters.Range(func(key, value interface{}) bool {
				entry := value.(*ipLimiter)
				if time.Since(entry.lastSeen) > 5*time.Minute {
					limiters.Delete(key)
				}
				return true
			})
			mu.Unlock()
		}
	}()

	getLimiter := func(ip string) *rate.Limiter {
		now := time.Now()
		if v, ok := limiters.Load(ip); ok {
			entry := v.(*ipLimiter)
			mu.Lock()
			entry.lastSeen = now
			mu.Unlock()
			return entry.limiter
		}

		limiter := rate.NewLimiter(rate.Limit(rps), burst)
		limiters.Store(ip, &ipLimiter{limiter: limiter, lastSeen: now})
		return limiter
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}

			if !getLimiter(ip).Allow() {
				http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
