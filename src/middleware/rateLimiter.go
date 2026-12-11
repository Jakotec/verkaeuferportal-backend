package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
	"verkaeuferportal-backend/src/generic"

	"golang.org/x/time/rate"
)

func IPRateLimiter(maxRequests int, windowMinutes int, blockMinutes int, next http.Handler) http.Handler {
	limit := rateLimiter(maxRequests, windowMinutes, blockMinutes, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve IP address: "+err.Error())
			return
		}

		limit(w, r, ip, slog.String("ip", ip))
	})
}

func UserRateLimiter(maxRequests int, windowMinutes int, blockMinutes int, next http.Handler) http.Handler {
	limit := rateLimiter(maxRequests, windowMinutes, blockMinutes, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userSession, ok := GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found")
			return
		}

		limit(w, r, strconv.Itoa(userSession.IdUser), slog.Int("idUser", userSession.IdUser))
	})
}

func rateLimiter(maxRequests int, windowMinutes int, blockMinutes int, next http.Handler) func(http.ResponseWriter, *http.Request, string, slog.Attr) {
	var (
		rateLimiters = make(map[string]*rate.Limiter)
		blocked      = make(map[string]time.Time)
		mu           sync.Mutex
	)

	return func(w http.ResponseWriter, r *http.Request, key string, client slog.Attr) {
		mu.Lock()
		now := time.Now()
		if now.Before(blocked[key]) {
			mu.Unlock()
			generic.Error(w, 429, 42900, "Too many requests. Try again later.")
			return
		}
		delete(blocked, key)

		limiter := rateLimiters[key]
		if limiter == nil {
			windowDuration := time.Duration(windowMinutes) * time.Minute
			limiter = rate.NewLimiter(rate.Every(windowDuration/time.Duration(maxRequests)), maxRequests)
			rateLimiters[key] = limiter
		}
		if !limiter.AllowN(now, 1) {
			blocked[key] = now.Add(time.Duration(blockMinutes) * time.Minute)
			mu.Unlock()
			slog.Warn("Rate limit exceeded", client)
			generic.Error(w, 429, 42900, "Too many requests. Try again later.")
			return
		}
		mu.Unlock()

		next.ServeHTTP(w, r)
	}
}
