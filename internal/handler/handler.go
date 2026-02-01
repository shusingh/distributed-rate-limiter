package handler

import (
	"encoding/json"
	"net/http"

	"github.com/shubhamsingh/distributed-rate-limiter/internal/limiter"
)

type checkRequest struct {
	ClientID string `json:"client_id"`
}

// New returns a *http.ServeMux with the rate limiter routes registered.
func New(rl *limiter.RateLimiter) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /ratelimit/check", handleCheck(rl))
	mux.HandleFunc("GET /health", handleHealth())
	return mux
}

func handleCheck(rl *limiter.RateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req checkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json body"}`, http.StatusBadRequest)
			return
		}
		if req.ClientID == "" {
			http.Error(w, `{"error":"client_id is required"}`, http.StatusBadRequest)
			return
		}

		result := rl.Check(r.Context(), req.ClientID)

		w.Header().Set("Content-Type", "application/json")
		if !result.Allowed {
			w.WriteHeader(http.StatusTooManyRequests)
		}
		json.NewEncoder(w).Encode(result)
	}
}

func handleHealth() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	}
}
