package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"
	"verkaeuferportal-backend/src/generic"

	"golang.org/x/time/rate"
)

func IPRateLimiter(maxRequests int, windowMinutes int, blockMinutes int, next http.Handler) http.Handler {
	var (
		rateLimiters = make(map[string]*rate.Limiter)
		blockedIPs   = make(map[string]time.Time)
		mu           sync.Mutex
	)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve IP address: "+err.Error())
			return
		}

		mu.Lock()
		now := time.Now()
		if now.Before(blockedIPs[ip]) {
			mu.Unlock()
			generic.Error(w, 429, 42900, "Too many requests. Try again later.")
			return
		}
		delete(blockedIPs, ip)

		limiter := rateLimiters[ip]
		if limiter == nil {
			windowDuration := time.Duration(windowMinutes) * time.Minute
			limiter = rate.NewLimiter(rate.Every(windowDuration/time.Duration(maxRequests)), maxRequests)
			rateLimiters[ip] = limiter
		}
		if !limiter.AllowN(now, 1) {
			blockedIPs[ip] = now.Add(time.Duration(blockMinutes) * time.Minute)
			mu.Unlock()
			slog.Warn("Rate limit exceeded", "ip", ip)
			generic.Error(w, 429, 42900, "Too many requests. Try again later.")
			return
		}
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
