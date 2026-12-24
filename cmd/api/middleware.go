package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Sofonias-M/addis-eats-backend.git/internal/auth"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"
	"golang.org/x/time/rate"
)

type contextKey string

const (
	requestIDKey  contextKey = "requestID"
	loggerKey     contextKey = "logger"
	authClaimsKey contextKey = "authClaims"
)

func authenticatedUserFrom(r *http.Request) (*auth.Claims, bool) {
	claims, ok := r.Context().Value(authClaimsKey).(*auth.Claims)
	return claims, ok && claims != nil
}

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*client
}

func newRateLimiter() *rateLimiter {
	rl := &rateLimiter{clients: make(map[string]*client)}
	go rl.cleanupOldClients()
	return rl
}

// clientKey extracts the client IP address from RemoteAddr for rate-limiting.
func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		if r.RemoteAddr != "" {
			return r.RemoteAddr
		}
		return "unknown"
	}
	return host
}

func (rl *rateLimiter) getClient(key string, r rate.Limit, b int) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	c, exists := rl.clients[key]
	if !exists {
		limiter := rate.NewLimiter(r, b)
		rl.clients[key] = &client{limiter: limiter, lastSeen: time.Now()}
		return limiter
	}

	c.lastSeen = time.Now()
	return c.limiter
}

func (rl *rateLimiter) cleanupOldClients() {
	for {
		time.Sleep(5 * time.Minute)
		now := time.Now()
		rl.mu.Lock()
		for k, c := range rl.clients {
			if now.Sub(c.lastSeen) > 30*time.Minute {
				delete(rl.clients, k)
			}
		}
		rl.mu.Unlock()
	}
}

// Global per-client rate limit middleware (2 req/sec, burst allowance 4)
func (app *application) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := clientKey(r)
		limiter := app.limiter.getClient(key, rate.Limit(2), 4)

		if !limiter.Allow() {
			app.rateLimitExceeded(w, r, 1) // Returns 429 with Retry-After header
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (app *application) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			app.invalidToken(w, r)
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
		if token == "" {
			app.invalidToken(w, r)
			return
		}

		claims, err := app.tokens.VerifyAccessToken(token)
		if err != nil {
			app.invalidToken(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), authClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestIDFrom(r *http.Request) string {
	id, ok := r.Context().Value(requestIDKey).(string)
	if !ok {
		return "unknown"
	}
	return id
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

func (sw *statusWriter) Write(b []byte) (int, error) {
	n, err := sw.ResponseWriter.Write(b)
	sw.written += n
	return n, err
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Connection", "close")
				app.serverError(w, r, fmt.Errorf("panic: %v", rec))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// requestID derives a logger carrying request_id and injects both into Context [8-10].
func (app *application) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = newID()
		} else if len(id) > 64 {
			id = id[:64]
		}
		w.Header().Set("X-Request-Id", id)
		// Attach the correlation ID to the request context [8, 10]
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// logRequest emits structured log records for completed requests [8, 13, 14].
func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		// Skip/demote GET /v1/health logging to eliminate health-check noise [8, 15]
		if r.URL.Path == "/v1/health" {
			return
		}
		// Emit single structured record with constant message "request completed" [13, 14, 26]
		loggerFrom(r).Info(
			"request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(), // Numeric duration, not formatted string [13, 14]
			"bytes", sw.written,
		)
	})
}

func (app *application) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (app *application) enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin != "" && app.config.origins != nil && slices.Contains(app.config.origins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// requireRole constructs middleware that verifies user roles using a fail-closed allow-list.
func (app *application) requireRole(roles ...user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := authenticatedUserFrom(r)
			if !ok {
				app.invalidToken(w, r)
				return
			}

			// Fail closed: reject if claims role is not explicitly allowed.
			if !slices.Contains(roles, user.Role(claims.Role)) {
				app.forbidden(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// package main

// import (
// 	"context"
// 	"crypto/rand"
// 	"encoding/hex"
// 	"fmt"
// 	"net/http"
// 	"slices"
// 	"time"
// )

// // contextKey uses an unexported custom type to prevent collision with third-party context keys [10, 11].
// type contextKey string

// const requestIDKey contextKey = "requestID"

// // requestIDFrom extracts the request correlation ID from the request context [11].
// func requestIDFrom(r *http.Request) string {
// 	id, ok := r.Context().Value(requestIDKey).(string)
// 	if !ok {
// 		return "unknown"
// 	}
// 	return id
// }

// // newRequestID generates a random request correlation ID.
// func newRequestID() string {
// 	b := make([]byte, 16)
// 	if _, err := rand.Read(b); err != nil {
// 		return fmt.Sprintf("req-%d", time.Now().UnixNano())
// 	}
// 	return "req-" + hex.EncodeToString(b)
// }

// // statusWriter wraps http.ResponseWriter via struct embedding to capture the HTTP status code [8, 9].
// type statusWriter struct {
// 	http.ResponseWriter
// 	status int
// }

// // WriteHeader shadows the embedded method to record the written HTTP status code [8, 9].
// func (sw *statusWriter) WriteHeader(code int) {
// 	sw.status = code
// 	sw.ResponseWriter.WriteHeader(code)
// }

// // 1. recoverPanic MUST be outermost to catch panics anywhere in the chain [3, 4].
// func (app *application) recoverPanic(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		defer func() {
// 			if rec := recover(); rec != nil {
// 				// Signal the HTTP server to close the connection after responding [19, 20]
// 				w.Header().Set("Connection", "close")
// 				app.serverError(w, fmt.Errorf("panic: %v", rec))
// 			}
// 		}()
// 		next.ServeHTTP(w, r)
// 	})
// }

// // 2. requestID assigns or sanitizes X-Request-Id and stores it in the Context [12, 21].
// func (app *application) requestID(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		id := r.Header.Get("X-Request-Id")
// 		if id == "" {
// 			id = newRequestID() // Generates crypto-random request ID
// 		} else {
// 			// Cap length and sanitize untrusted incoming request IDs [12]
// 			if len(id) > 64 {
// 				id = id[:64]
// 			}
// 		}
// 		w.Header().Set("X-Request-Id", id)
// 		ctx := context.WithValue(r.Context(), requestIDKey, id)
// 		next.ServeHTTP(w, r.WithContext(ctx)) // Pass new request containing Context [11, 21]
// 	})
// }

// // 3. logRequest logs request method, path, HTTP status, duration, and correlation ID [8].
// func (app *application) logRequest(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		start := time.Now()
// 		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
// 		next.ServeHTTP(sw, r) // Pass wrapped statusWriter down the chain [8, 9]
// 		app.logger.Printf(
// 			"%s %s %d %s %s",
// 			r.Method,
// 			r.URL.Path,
// 			sw.status,
// 			time.Since(start).Round(time.Millisecond),
// 			requestIDFrom(r),
// 		)
// 	})
// }

// // 4. secureHeaders sets baseline HTTP security headers before writing the response [7, 16].
// func (app *application) secureHeaders(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.Header().Set("X-Content-Type-Options", "nosniff")
// 		w.Header().Set("X-Frame-Options", "DENY")
// 		w.Header().Set("Referrer-Policy", "no-referrer")
// 		next.ServeHTTP(w, r)
// 	})
// }

// // 5. enableCORS enforces origin whitelisting and short-circuits OPTIONS preflights [14, 15].
// func (app *application) enableCORS(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.Header().Add("Vary", "Origin") // Informs caches that responses depend on Origin [14, 15]
// 		origin := r.Header.Get("Origin")
// 		if origin != "" && app.config.origins != nil && slices.Contains(app.config.origins, origin) {
// 			w.Header().Set("Access-Control-Allow-Origin", origin)
// 			// Handle CORS preflight OPTIONS request [13, 14]
// 			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
// 				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
// 				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id")
// 				w.Header().Set("Access-Control-Max-Age", "600")
// 				w.WriteHeader(http.StatusNoContent) // Return 204 No Content [13, 14]
// 				return                              // Short-circuit without calling next [10, 15]
// 			}
// 		}
// 		next.ServeHTTP(w, r)
// 	})
// }
