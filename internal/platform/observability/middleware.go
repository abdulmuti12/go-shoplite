package observability

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---- Request ID + access log ----

type ctxKey string

const requestIDKey ctxKey = "request-id"

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// RequestLogger adds a request ID and a one-line access log per request.
type RequestLogger struct {
	Next http.Handler
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	return w.ResponseWriter.Write(b)
}
// Flush records the eventual status only if nothing has been written yet.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		if w.status == 0 {
			w.status = 200
		}
		f.Flush()
	}
}

func (m *RequestLogger) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := "req-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	r = r.WithContext(WithRequestID(r.Context(), id))
	capture := &statusWriter{ResponseWriter: w}
	m.Next.ServeHTTP(capture, r)
	log.Printf("%s %s %d %s id=%s", r.Method, r.URL.Path, capture.status, time.Since(start).Round(time.Microsecond), id)
}

// ---- Per-IP token-bucket rate limiter (burst-aware) ----

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

type RateLimiter struct {
	mu     sync.Mutex
	limits map[string]*bucket
	rate   float64
	burst  int
}

// NewRateLimiter returns a limiter at rpm requests/minute with an initial
// burst of `burst`. If rpm <= 0 the limiter is disabled (always allows).
func NewRateLimiter(rpm, burst int) *RateLimiter {
	rl := &RateLimiter{
		limits: map[string]*bucket{},
		rate:   0,
		burst:  burst,
	}
	if rpm > 0 {
		rl.rate = float64(rpm) / 60.0
	}
	if burst < 1 {
		rl.burst = 1
	}
	go rl.gc()
	return rl
}

func (rl *RateLimiter) gc() {
	t := time.NewTicker(time.Minute)
	for range t.C {
		rl.mu.Lock()
		for k, b := range rl.limits {
			if time.Since(b.lastSeen) > time.Minute {
				delete(rl.limits, k)
			}
		}
		rl.mu.Unlock()
	}
}

// AllowRate returns true if the given ip may proceed; the bucket is scaled
// by burstFactor.
func (rl *RateLimiter) AllowRate(ip string, burstFactor int) bool {
	if rl.rate == 0 {
		return true
	}
	if burstFactor < 1 {
		burstFactor = 1
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	b, ok := rl.limits[ip]
	if !ok {
		b = &bucket{tokens: float64(rl.burst * burstFactor), lastSeen: time.Now()}
		rl.limits[ip] = b
	}
	now := time.Now()
	elapsed := now.Sub(b.lastSeen).Seconds()
	b.lastSeen = now
	b.tokens += elapsed * rl.rate * float64(burstFactor)
	if b.tokens > float64(rl.burst*burstFactor) {
		b.tokens = float64(rl.burst * burstFactor)
	}
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// clientIP extracts the client IP from the request.
//
// TRUST_PROXY: when set (env TRUST_PROXY=1), X-Forwarded-For is read from
// the *first* entry (the real client). When unset, X-Forwarded-For is ignored
// and RemoteAddr is used instead, so a misconfigured proxy can't spoof IPs.
func clientIP(r *http.Request) string {
	if os.Getenv("TRUST_PROXY") == "1" {
		if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
			// first entry = originating client; later entries are proxy hops
			return strings.TrimSpace(strings.Split(fwd, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// authBurstPaths are path prefixes that get 5× the normal burst allowance.
// The match is against the resolved path, not a substring scan.
var authBurstPaths = []string{
	"/api/admins/login",
	"/api/customers/register",
	"/api/customers/login-customer",
	"/api/customers/social-register-auth",
	"/api/customers/social-login",
}

func isAuthBurst(path string) bool {
	for _, p := range authBurstPaths {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// RateLimit enforces the per-IP limit. Auth endpoints get 5× the base burst.
type RateLimit struct {
	Next http.Handler
	RL   *RateLimiter
}

func (m *RateLimit) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	burst := 1
	if isAuthBurst(r.URL.Path) {
		burst = 5
	}
	if !m.RL.AllowRate(ip, burst) {
		w.Header().Set("Retry-After", "1")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"success":false,"error":"Rate Limit Exceeded","message":"Terlalu banyak permintaan, coba lagi setelah beberapa detik"}`))
		return
	}
	m.Next.ServeHTTP(w, r)
}

// Healthz is a load-balancer-friendly liveness endpoint.
func Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","ts":` + strconv.FormatInt(time.Now().Unix(), 10) + `}`))
}
