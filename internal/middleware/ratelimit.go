package middleware

import (
	"encoding/json"
	"net"
	"net/http"

	"github.com/shubhamsingh/distributed-rate-limiter/internal/limiter"
)

// RateLimit returns middleware that rate-limits requests by client IP.
// If an X-Forwarded-For header is present, it is used instead.
func RateLimit(rl *limiter.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := clientIP(r)
			result := rl.Check(r.Context(), key)

			if !result.Allowed {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(result)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
