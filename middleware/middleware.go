package middleware

import (
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, r)

		log.Printf("%s %s %d %s", r.Method, r.RequestURI, rec.status, time.Since(start))
	})
}

func MaxBodySizeMiddleware(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			next.ServeHTTP(w, r)
		})
	}
}

type rateLimiter struct {
	tokens     int
	lastRefill time.Time
}

var (
	visitors   = make(map[string]*rateLimiter)
	visitorsMu sync.Mutex
)

func RateLimitMiddleware(maxTokens int, refillInterval time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				http.Error(w, "invalid remote address", http.StatusInternalServerError)
				return
			}

			visitorsMu.Lock()
			limiter, ok := visitors[ip]
			if !ok {
				limiter = &rateLimiter{tokens: maxTokens, lastRefill: time.Now()}
				visitors[ip] = limiter
			}

			now := time.Now()
			if now.Sub(limiter.lastRefill) >= refillInterval {
				limiter.tokens = maxTokens
				limiter.lastRefill = now
			}

			if limiter.tokens <= 0 {
				visitorsMu.Unlock()
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}

			limiter.tokens--
			visitorsMu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}
