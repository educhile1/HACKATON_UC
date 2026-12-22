package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

type limiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter applies token-bucket throttling keyed by identity+route for
// authenticated requests and by client IP for public endpoints.
type RateLimiter struct {
	mu                sync.Mutex
	entries           map[string]*limiterEntry
	rps               rate.Limit
	burst             int
	trustProxyHeaders bool
	lastCleanup       time.Time
}

// NewRateLimiter creates an in-memory bounded token-bucket limiter.
// For multi-replica cloud deployments, enforce a distributed limit at WAF/API GW or Redis.
func NewRateLimiter(rps float64, burst int, trustProxyHeaders bool) *RateLimiter {
	return &RateLimiter{
		entries:           make(map[string]*limiterEntry),
		rps:               rate.Limit(rps),
		burst:             burst,
		trustProxyHeaders: trustProxyHeaders,
		lastCleanup:       time.Now(),
	}
}

// Middleware returns an http.Handler middleware enforcing the rate limit.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := rl.bucketKey(r)
		if !rl.allow(key) {
			w.Header().Set("Retry-After", "1")
			httpx.WriteProblem(w, r, http.StatusTooManyRequests, "Too Many Requests", "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) bucketKey(r *http.Request) string {
	route := r.Method + " " + r.URL.Path
	if id, ok := auth.FromContext(r.Context()); ok && id.Subject != "" {
		return "id:" + id.TenantID + ":" + id.Subject + ":" + route
	}
	return "ip:" + rl.clientIP(r) + ":" + route
}

func (rl *RateLimiter) clientIP(r *http.Request) string {
	if rl.trustProxyHeaders {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			if first, _, ok := strings.Cut(xff, ","); ok {
				return strings.TrimSpace(first)
			}
			return xff
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (rl *RateLimiter) allow(key string) bool {
	now := time.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastCleanup) > time.Minute {
		cutoff := now.Add(-3 * time.Minute)
		for k, e := range rl.entries {
			if e.lastSeen.Before(cutoff) {
				delete(rl.entries, k)
			}
		}
		rl.lastCleanup = now
	}

	entry, ok := rl.entries[key]
	if !ok {
		entry = &limiterEntry{
			limiter: rate.NewLimiter(rl.rps, rl.burst),
		}
		rl.entries[key] = entry
	}
	entry.lastSeen = now
	return entry.limiter.Allow()
}
