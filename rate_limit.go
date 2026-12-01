package main

import (
	"net"
	"net/http"
	"sync"

	"golang.org/x/time/rate"
)

var (
	visitors = make(map[string]*rate.Limiter)
	mu       sync.Mutex
)

func getVisitor(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	limiter, exists := visitors[ip]

	if !exists {
		limiter = rate.NewLimiter(10, 20)
		visitors[ip] = limiter
	}

	return limiter
}

func RateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)

		if err != nil {
			host = r.RemoteAddr
		}

		limiter := getVisitor(host)

		if !limiter.Allow() {
			http.Error(
				w,
				"Terlalu banyak request. Coba lagi nanti.",
				http.StatusTooManyRequests,
			)
			return
		}

		next(w, r)
	}
}
